package library

import (
	"app/handlers/libraryevents"
	"app/jobs"
	"app/linkmeta"
	"app/models"
	"context"
	"fmt"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"net/url"

	"slices"
	"strconv"
	"strings"
)

type Filters struct {
	Q        string `json:"q"`
	Page     int    `json:"page"`
	Category string `json:"category"`
	Tag      string `json:"tag"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Q, rule.Max(200)), rule.Field(&f.Category, rule.Max(models.MaxCategoryLength)), rule.Field(&f.Tag, rule.Max(models.MaxTagLength)), rule.Field(&f.Page, rule.Min(1), rule.Max(1000000)))
}

type Card struct {
	Category    *string   `json:"category"`
	Tags        []string  `json:"tags"`
	FileURL     string    `json:"file_url"`
	HasFile     bool      `json:"has_file"`
	Previewable bool      `json:"previewable"`
	Extension   string    `json:"extension"`
	Mime        *string   `json:"mime"`
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	Type        string    `json:"type"`
	OpenURL     string    `json:"open_url"`
	External    bool      `json:"external"`
	Href        string    `json:"href"`
	PreviewURL  string    `json:"preview_url"`
	Meta        string    `json:"meta"`
	CreatedAt   time.Time `json:"created_at"`
	Processing  bool      `json:"processing"`
}

type Listing struct {
	Labels   LabelOptions `json:"labels"`
	Items    []Card       `json:"items"`
	Previous string       `json:"previous"`
	Next     string       `json:"next"`
	Page     int          `json:"page"`
	Pages    int          `json:"pages"`
}

func Index(r *web.Request) *web.Response {
	f, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if f.Page == 0 {
		f.Page = 1
	}
	f.Category = strings.ToLower(strings.Join(strings.Fields(f.Category), " "))
	f.Tag = strings.ToLower(strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(f.Tag), "#")), " "))
	userID := models.CurrentUser(r).ID
	return inertia.Render("Library", inertia.Props{
		"search":   f.Q,
		"category": f.Category,
		"tag":      f.Tag,
		"title":    "Saved",
		"library": inertia.Lazy(func(ctx context.Context) (Listing, error) {
			return listing(ctx, userID, f)
		}).Live(libraryevents.Changed{UserID: userID}),
	}).WithHeader("Cache-Control", "no-store")
}

func listing(ctx context.Context, userID int64, f Filters) (Listing, error) {
	result := Listing{Items: []Card{}, Page: f.Page}
	query := model.Query[models.Item]().WhereEq("user_id", userID)
	if f.Category != "" {
		query = query.WhereEq("category_key", f.Category)
	}
	if f.Tag != "" {
		query = query.WhereJSONContains("tags", f.Tag)
	}
	if f.Q != "" {
		pattern := "%" + f.Q + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Item]) *model.Builder[models.Item] {
			return q.Where("title", "like", pattern).OrWhere("notes", "like", pattern).OrWhere("url", "like", pattern).OrWhere("original_name", "like", pattern).OrWhere("description", "like", pattern).OrWhere("site_name", "like", pattern).OrWhere("article_text", "like", pattern).OrWhere("category", "like", pattern).OrWhere("tags", "like", pattern)
		})
	}
	total, err := query.Count(ctx)
	if err != nil {
		return result, err
	}
	result.Pages = max(1, (total+23)/24)
	items, err := query.OrderByDesc("created_at").OrderByDesc("id").Limit(24).Offset((f.Page - 1) * 24).Get(ctx)
	if err != nil {
		return result, err
	}
	for _, item := range items {
		href := item.Href()
		if item.URL != nil {
			href = *item.URL
		} else if item.Path != nil {
			href = item.FileURL()
		}
		preview, meta := "", ""
		if item.PreviewPath != nil {
			preview = item.PreviewURL()
		}
		if item.Size != nil {
			meta = item.ReadableSize()
		} else if item.Title != item.Domain() {
			meta = item.Source()
		}
		fileURL, extension := "", ""
		if item.Path != nil {
			fileURL, extension = item.FileURL(), item.Extension()
		}
		result.Items = append(result.Items, Card{Category: item.Category, Tags: models.CleanTags(item.Tags.V), FileURL: fileURL, HasFile: item.Path != nil, Previewable: item.Previewable(), Mime: item.Mime, Extension: extension, ID: item.ID, Title: item.Title, Description: item.Description, Type: item.Type, OpenURL: href, External: item.URL != nil, Href: item.Href(), PreviewURL: preview, Meta: meta, CreatedAt: item.CreatedAt, Processing: item.Processing})
	}
	if f.Page > 1 {
		result.Previous = pageURL(f, f.Page-1)
	}
	if f.Page < result.Pages {
		result.Next = pageURL(f, f.Page+1)
	}
	result.Labels, err = Labels(ctx, userID)
	return result, err
}

func pageURL(filters Filters, page int) string {
	query := url.Values{"page": {fmt.Sprint(page)}}
	if filters.Q != "" {
		query.Set("q", filters.Q)
	}
	if filters.Category != "" {
		query.Set("category", filters.Category)
	}
	if filters.Tag != "" {
		query.Set("tag", filters.Tag)
	}
	return "/?" + query.Encode()
}

type NewItem struct {
	Category *string       `json:"category"`
	Tags     []string      `json:"tags"`
	Title    *string       `json:"title"`
	URL      *string       `json:"url"`
	Notes    *string       `json:"notes"`
	Files    []*web.Upload `json:"files"`
}

func (f *NewItem) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Category, rule.Max(models.MaxCategoryLength)), rule.Field(&f.Tags, rule.Max(models.MaxTags), rule.Each(rule.Max(models.MaxTagLength))), rule.Field(&f.Title, rule.Max(255)), rule.Field(&f.URL, rule.URLSchemes("http", "https"), rule.Max(8192)), rule.Field(&f.Notes, rule.Max(10000)), rule.Field(&f.Files, rule.Max(10), rule.Each(rule.File, rule.Max(models.MaxUploadSize/1024), rule.Extensions(models.UploadExtensions...))))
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
			item.Category = models.CleanCategory(f.Category)
			item.CategoryKey = models.CategoryKey(item.Category)
			item.Tags = db.NewJSON(models.CleanTags(f.Tags))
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
			item := models.Item{Category: models.CleanCategory(f.Category), Tags: db.NewJSON(models.CleanTags(f.Tags)), UserID: models.CurrentUser(r).ID, Title: title, Notes: f.Notes, Type: kind, Processing: true, ContentHash: &hash, Path: &path, Mime: &mime, OriginalName: &file.Name, Size: &file.Size}
			item.CategoryKey = models.CategoryKey(item.Category)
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
	query := model.Query[models.Item]().WhereEq("user_id", models.CurrentUser(r).ID)
	key := r.PathValue("item")
	item, err := query.WhereEq("public_id", key).First(r)
	if db.IsNotFound(err) {
		if id, parseErr := strconv.ParseInt(key, 10, 64); parseErr == nil && id > 0 {
			return query.Find(r, id)
		}
	}
	return item, err
}
func Show(r *web.Request) *web.Response {
	item, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	if r.PathValue("item") != item.PublicID {
		return web.Redirect(item.Href())
	}
	return inertia.Render("Item", inertia.Props{
		"title":  item.Title,
		"labels": inertia.Lazy(func(ctx context.Context) (LabelOptions, error) { return Labels(ctx, item.UserID) }).Live(libraryevents.Changed{UserID: item.UserID}),
		"item": inertia.Lazy(func(ctx context.Context) (map[string]any, error) {
			fresh, err := model.Query[models.Item]().WhereEq("user_id", item.UserID).Find(ctx, item.ID)
			if err != nil {
				return nil, err
			}
			return ItemProps(fresh), nil
		}).Live(libraryevents.Changed{UserID: item.UserID}),
	}).WithHeader("Cache-Control", "no-store")
}

type Changes struct {
	Category validation.Sometimes[*string]  `json:"category"`
	Tags     validation.Sometimes[[]string] `json:"tags"`
	Title    validation.Sometimes[string]   `json:"title"`
	Notes    validation.Sometimes[*string]  `json:"notes"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Category, rule.Max(models.MaxCategoryLength)), rule.Field(&f.Tags, rule.Max(models.MaxTags), rule.Each(rule.Max(models.MaxTagLength))), rule.Field(&f.Title, rule.Required, rule.Max(255)), rule.Field(&f.Notes, rule.Max(10000)))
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
	if f.Category.Present {
		values["labels_edited"] = true
		category := models.CleanCategory(f.Category.Value)
		values["category"], values["category_key"] = category, models.CategoryKey(category)
	}
	if f.Tags.Present {
		values["labels_edited"] = true
		values["tags"] = db.NewJSON(models.CleanTags(f.Tags.Value))
	}
	if f.Title.Present {
		values["title"], values["title_custom"] = f.Title.Value, true
	}
	if f.Notes.Present {
		values["notes"] = f.Notes.Value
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

func ItemProps(item models.Item) map[string]any {
	preview := ""
	if item.PreviewPath != nil {
		preview = item.PreviewURL()
	}
	return map[string]any{
		"ai_error": item.AIError,
		"id":       item.ID, "title": item.Title, "description": item.Description,
		"category": item.Category, "tags": models.CleanTags(item.Tags.V),
		"extension": item.Extension(),
		"notes":     item.Notes, "type": item.Type, "url": item.URL,
		"source": item.Source(), "created_at": item.CreatedAt,
		"href": item.Href(), "file_url": item.FileURL(), "preview_url": preview,
		"previewable": item.Previewable(), "has_file": item.Path != nil,
		"has_article":   item.ArticleText != nil && *item.ArticleText != "",
		"original_name": item.OriginalName, "readable_size": item.ReadableSize(),
		"processing": item.Processing, "preview_error": item.PreviewError,
	}
}

type CategoryOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}
type LabelOptions struct {
	Categories []CategoryOption `json:"categories"`
	Tags       []string         `json:"tags"`
}

func Labels(ctx context.Context, userID int64) (LabelOptions, error) {
	rows, err := db.Table("items").WhereEq("user_id", userID).Select("category", "tags").Get[struct {
		Category *string
		Tags     db.JSON[[]string]
	}](ctx)
	result := LabelOptions{Categories: []CategoryOption{}, Tags: []string{}}
	if err != nil {
		return result, err
	}
	categories := map[string]string{}
	tags := map[string]bool{}
	for _, row := range rows {
		if category := models.CleanCategory(row.Category); category != nil {
			key := *models.CategoryKey(category)
			if _, exists := categories[key]; !exists {
				categories[key] = *category
			}
		}
		for _, tag := range row.Tags.V {
			tags[tag] = true
		}
	}
	for key, label := range categories {
		result.Categories = append(result.Categories, CategoryOption{Value: key, Label: label})
	}
	slices.SortFunc(result.Categories, func(a, b CategoryOption) int { return strings.Compare(a.Value, b.Value) })
	for tag := range tags {
		result.Tags = append(result.Tags, tag)
	}
	slices.Sort(result.Tags)
	return result, nil
}
