package jobs

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"app/actions"
	"app/libraryarchive"
	"app/linkmeta"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
)

type ImportLibrary struct{ ImportID int64 }

func (ImportLibrary) JobOptions() queue.Options {
	return queue.Options{Queue: "default", Tries: 2, Backoff: []time.Duration{10 * time.Second}, Timeout: 5 * time.Minute}
}
func (j ImportLibrary) Handle(ctx context.Context) error {
	transfer, err := model.Find[models.LibraryImport](ctx, j.ImportID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if transfer.Status == "complete" {
		return nil
	}
	disk := storage.From(ctx).Disk("local")
	file, err := disk.ReadStream(ctx, transfer.Path)
	if err != nil {
		return err
	}
	defer file.Close()
	archive, err := libraryarchive.Read(file)
	if err != nil {
		return queue.Fail(err)
	}
	prepared := make([]models.Item, 0, len(archive.Records))
	paths := []string{}
	committed := false
	defer func() {
		if !committed {
			for _, path := range paths {
				_ = disk.Delete(context.WithoutCancel(ctx), path)
			}
		}
	}()
	for _, record := range archive.Records {
		if err := ctx.Err(); err != nil {
			return err
		}
		var item models.Item
		if record.URL != nil {
			kind := "link"
			u, _ := url.Parse(*record.URL)
			if u.Hostname() == "youtu.be" || u.Hostname() == "youtube.com" || u.Hostname() == "www.youtube.com" || u.Hostname() == "vimeo.com" {
				kind = "video"
			}
			item = models.Item{UserID: transfer.UserID, URL: record.URL, URLKey: new(linkmeta.URLKey(*record.URL)), Type: kind, Processing: true}
		} else {
			source, err := archive.Files[record.File].Open()
			if err != nil {
				return queue.Fail(fmt.Errorf("could not read exported file"))
			}
			item, err = actions.PrepareFile(ctx, transfer.UserID, record.OriginalName, record.Size, source)
			source.Close()
			if err != nil {
				return queue.Fail(fmt.Errorf("archive file is incomplete or invalid"))
			}
			paths = append(paths, *item.Path)
		}
		item.Category = models.CleanCategory(record.Category)
		item.CategoryKey = models.CategoryKey(item.Category)
		item.Tags = db.NewJSON(models.CleanTags(record.Tags))
		item.Title = record.Title
		item.TitleCustom = record.TitleCustom
		item.Notes = record.Notes
		item.Description = record.Description
		item.SiteName = record.SiteName
		item.ArticleText = record.ArticleText
		if !record.CreatedAt.IsZero() {
			item.CreatedAt = record.CreatedAt
		}
		prepared = append(prepared, item)
	}
	imported, skipped := 0, 0
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, item := range prepared {
			if item.URLKey != nil {
				exists, err := model.Query[models.Item]().WhereEq("user_id", transfer.UserID).WhereEq("url_key", *item.URLKey).Exists(ctx)
				if err != nil {
					return err
				}
				if exists {
					skipped++
					continue
				}
				if err := model.Create(ctx, &item); err != nil {
					return err
				}
			} else {
				created, err := actions.CreateFile(ctx, &item)
				if err != nil {
					return err
				}
				if !created {
					skipped++
					continue
				}
			}
			imported++
			if _, err := queue.OnConnection("database").Dispatch(ctx, ProcessItem{ItemID: item.ID}); err != nil {
				return err
			}
		}
		_, err := model.Query[models.LibraryImport]().WhereEq("id", transfer.ID).Update(ctx, db.Values{"status": "complete", "error": nil, "imported": imported, "skipped": skipped})
		return err
	})
	if err != nil {
		return err
	}
	committed = true
	_ = disk.Delete(ctx, transfer.Path)
	return nil
}
func (j ImportLibrary) Failed(ctx context.Context, cause error) error {
	transfer, err := model.Find[models.LibraryImport](ctx, j.ImportID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	message := "Import failed. Choose a valid Stash export and try again."
	if _, err := model.Query[models.LibraryImport]().WhereEq("id", j.ImportID).Update(ctx, db.Values{"status": "failed", "error": message}); err != nil {
		return err
	}
	_ = storage.From(ctx).Disk("local").Delete(ctx, transfer.Path)
	return nil
}
