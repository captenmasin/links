package previewretries

import (
	"app/handlers/library"
	"app/jobs"
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	item, err := library.Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		changed, err := model.Query[models.Item]().WhereEq("id", item.ID).WhereEq("processing", false).Update(ctx, db.Values{"processing": true, "preview_error": nil})
		if err != nil || changed == 0 {
			return err
		}
		_, err = queue.OnConnection("database").Dispatch(ctx, jobs.ProcessItem{ItemID: item.ID})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"processing": true})
	}
	return web.Redirect(item.Href()).With("status", "Refreshing preview.")
}
