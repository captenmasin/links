package library

import (
	"app/jobs"
	"app/linkmeta"
	"app/models"
	"context"
	"fmt"
	"go.laravel.com/queue"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"net/url"

	"slices"
	"strings"
)

type Filters struct {
	Q    string `json:"q"`
	Page int    `json:"page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Q, rule.Max(200)), rule.Field(&f.Page, rule.Min(1), rule.Max(1000000)))
}

type Card struct {
	models.Item
	OpenURL string
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Page == 0 {
		f.Page = 1
	}
	cards := []Card{}
	total := 0
	query := model.Query[models.Item]().WhereEq("user_id", models.CurrentUser(r).ID)
	if f.Q != "" {
		pattern := "%" + f.Q + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Item]) *model.Builder[models.Item] {
			return q.Where("title", "like", pattern).OrWhere("notes", "like", pattern).OrWhere("url", "like", pattern).OrWhere("original_name", "like", pattern).OrWhere("description", "like", pattern).OrWhere("site_name", "like", pattern).OrWhere("article_text", "like", pattern)
		})
	}
	total, err = query.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	items, err := query.OrderByDesc("created_at").OrderByDesc("id").Limit(24).Offset((f.Page - 1) * 24).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, item := range items {
		href := item.Href()
		if item.URL != nil {
			href = *item.URL
		} else if item.Path != nil {
			href = item.FileURL()
		}
		cards = append(cards, Card{Item: item, OpenURL: href})
	}

	pages := max(1, (total+23)/24)
	previous, next := "", ""
	if f.Page > 1 {
		previous = pageURL(f.Q, f.Page-1)
	}
	if f.Page < pages {
		next = pageURL(f.Q, f.Page+1)
	}
	return web.View("library", map[string]any{"Title": "Saved", "Search": f.Q, "Items": cards, "Previous": previous, "Next": next, "Page": f.Page, "Pages": pages}).WithHeader("Cache-Control", "no-store")
}

func pageURL(search string, page int) string {
	query := url.Values{"page": {fmt.Sprint(page)}}
	if search != "" {
		query.Set("q", search)
	}
	return "/?" + query.Encode()
}

type NewItem struct {
	Title *string       `json:"title"`
	URL   *string       `json:"url"`
	Notes *string       `json:"notes"`
	Files []*web.Upload `json:"files"`
}

func (f *NewItem) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Max(255)), rule.Field(&f.URL, rule.URLSchemes("http", "https"), rule.Max(8192)), rule.Field(&f.Notes, rule.Max(10000)), rule.Field(&f.Files, rule.Max(10), rule.Each(rule.File, rule.Max(153600), rule.Extensions("jpg", "jpeg", "png", "gif", "webp", "avif", "heic", "mp4", "mov", "webm", "m4v", "ogv", "mp3", "m4a", "wav", "ogg", "pdf", "txt", "md", "csv", "json", "zip", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "epub"))))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[NewItem]()
	if err != nil {
		return web.Fail(err)
	}
	if f.URL == nil && len(f.Files) == 0 {
		return web.Invalid("url", "Add a link or choose a file to save.")
	}
	disk := storage.From(r).Disk("local")
	paths := []string{}
	saved := 0
	err = db.Transaction(r, func(ctx context.Context) error {
		if f.URL != nil {
			u, _ := url.Parse(*f.URL)
			kind := "link"
			if slices.Contains([]string{"youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be", "vimeo.com", "www.vimeo.com"}, strings.ToLower(u.Hostname())) {
				kind = "video"
			}
			title := u.Hostname()
			if f.Title != nil {
				title = *f.Title
			}
			item := models.Item{UserID: models.CurrentUser(r).ID, Title: title, URL: f.URL, Notes: f.Notes, Type: kind}
			item.TitleCustom = f.Title != nil
			item.Processing = true
			key := linkmeta.URLKey(*f.URL)
			item.URLKey = &key
			exists, err := model.Query[models.Item]().WhereEq("user_id", item.UserID).WhereEq("url_key", key).Exists(ctx)
			if err != nil {
				return err
			}
			if !exists {
				if err := model.Create(ctx, &item); err != nil {
					if !db.IsUniqueViolation(err) {
						return err
					}
				} else {
					if _, err := queue.OnConnection("database").Dispatch(ctx, jobs.ProcessItem{ItemID: item.ID}); err != nil {
						return err
					}
					saved++
				}
			}
		}
		for _, file := range f.Files {
			source, err := file.Open()
			if err != nil {
				return err
			}
			hash, err := linkmeta.FileHash(source)
			source.Close()
			if err != nil {
				return err
			}
			exists, err := model.Query[models.Item]().WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("content_hash", hash).Exists(ctx)
			if err != nil {
				return err
			}
			if exists {
				continue
			}
			path, err := file.Store(ctx, disk, fmt.Sprintf("items/%d", models.CurrentUser(r).ID))
			if err != nil {
				return err
			}
			paths = append(paths, path)
			mime := file.ContentType()
			kind := "file"
			if strings.HasPrefix(mime, "image/") {
				kind = "image"
			} else if strings.HasPrefix(mime, "video/") {
				kind = "video"
			}
			title := file.Name
			if len([]rune(title)) > 255 {
				title = string([]rune(title)[:255])
			}
			if f.Title != nil && f.URL == nil && len(f.Files) == 1 {
				title = *f.Title
			}
			item := models.Item{UserID: models.CurrentUser(r).ID, Title: title, Notes: f.Notes, Type: kind, Processing: true, ContentHash: &hash, Path: &path, Mime: &mime, OriginalName: &file.Name, Size: &file.Size}
			if err := model.Create(ctx, &item); err != nil {
				if db.IsUniqueViolation(err) {
					_ = disk.Delete(ctx, path)
					continue
				}
				return err
			}
			if _, err := queue.OnConnection("database").Dispatch(ctx, jobs.ProcessItem{ItemID: item.ID}); err != nil {
				return err
			}
			saved++
		}
		return nil
	})
	if err != nil {
		for _, path := range paths {
			_ = disk.Delete(r, path)
		}
		return web.Fail(err)
	}
	message := "Saved to your library."
	if saved == 0 {
		message = "Already saved."
	} else if saved < len(f.Files)+boolCount(f.URL != nil) {
		message = fmt.Sprintf("%d saved; duplicates skipped.", saved)
	}
	if saved > 1 && saved == len(f.Files)+boolCount(f.URL != nil) {
		message = fmt.Sprintf("%d items saved to your library.", saved)
	}
	if r.ExpectsJSON() {
		r.Session().Flash("status", message)
		return web.Created(map[string]string{"message": message})
	}
	return web.Redirect("/").With("status", message)
}
func Owned(r *web.Request) (models.Item, error) {
	return model.Query[models.Item]().WhereEq("user_id", models.CurrentUser(r).ID).Find(r, r.PathValue("item"))
}
func Show(r *web.Request) *web.Response {
	item, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("item", map[string]any{"Title": item.Title, "Item": item}).WithHeader("Cache-Control", "no-store")
}

type Changes struct {
	Title validation.Sometimes[string] `json:"title"`
	Notes validation.Sometimes[string] `json:"notes"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(255)), rule.Field(&f.Notes, rule.Max(10000)))
}
func Update(r *web.Request) *web.Response {
	item, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{}
	if f.Title.Present {
		values["title"], values["title_custom"] = f.Title.Value, true
	}
	if f.Notes.Present {
		values["notes"] = nil
		if f.Notes.Value != "" {
			values["notes"] = f.Notes.Value
		}
	}
	if len(values) > 0 {
		if _, err := model.Query[models.Item]().WhereEq("id", item.ID).Update(r, values); err != nil {
			return web.Fail(err)
		}
	}
	return web.Back().With("status", "Changes saved.")
}
func Destroy(r *web.Request) *web.Response {
	item, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}
	for _, path := range []*string{item.Path, item.PreviewPath} {
		if path != nil {
			if err := storage.From(r).Disk("local").Delete(r, *path); err != nil {
				return web.Fail(err)
			}
		}
	}
	return web.Redirect("/").With("status", "Item deleted.")
}

func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
}
