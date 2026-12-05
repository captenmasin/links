package commands

import (
	"context"
	"net/url"

	"app/jobs"
	"app/linkmeta"
	"app/models"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
)

type RefreshItems struct{}

func (*RefreshItems) Name() string        { return "items:refresh" }
func (*RefreshItems) Description() string { return "Queue metadata and previews for saved items" }
func (*RefreshItems) Run(ctx context.Context, c *console.Console) error {
	count := 0
	for item, err := range model.Query[models.Item]().LazyByID(ctx, 100) {
		if err != nil {
			return err
		}
		values := db.Values{"processing": true, "preview_error": nil}
		var key, column string
		if item.URL != nil && item.URLKey == nil {
			key, column = linkmeta.URLKey(*item.URL), "url_key"
			u, _ := url.Parse(*item.URL)
			values["title_custom"] = item.Title != u.Hostname() && item.Title != item.Domain()
		} else if item.Path != nil && item.ContentHash == nil {
			file, err := storage.From(ctx).Disk("local").ReadStream(ctx, *item.Path)
			if err != nil {
				c.Warnf("Could not read file for item %d; left unchanged.", item.ID)
				continue
			}
			key, err = linkmeta.FileHash(file)
			file.Close()
			if err != nil {
				return err
			}
			column = "content_hash"
		}
		if column != "" {
			exists, err := model.Query[models.Item]().WhereEq("user_id", item.UserID).WhereEq(column, key).Exists(ctx)
			if err != nil {
				return err
			}
			if !exists {
				values[column] = key
			}
		}
		err = db.Transaction(ctx, func(ctx context.Context) error {
			if _, err := model.Query[models.Item]().WhereEq("id", item.ID).Update(ctx, values); err != nil {
				return err
			}
			_, err := queue.OnConnection("database").Dispatch(ctx, jobs.ProcessItem{ItemID: item.ID})
			return err
		})
		if err != nil {
			return err
		}
		count++
	}
	c.Linef("Queued %d saved items.", count)
	return nil
}
