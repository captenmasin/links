package jobs

import (
	"context"
	"time"

	"app/actions"
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
)

type ProcessItem struct{ ItemID int64 }

func (ProcessItem) JobOptions() queue.Options {
	return queue.Options{Queue: "previews", Tries: 3, Backoff: []time.Duration{10 * time.Second, time.Minute}, Timeout: 45 * time.Second}
}

func (j ProcessItem) Handle(ctx context.Context) error {
	item, err := model.Find[models.Item](ctx, j.ItemID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !item.Processing {
		return nil
	}
	return actions.ProcessItem(ctx, item)
}

func (j ProcessItem) Failed(ctx context.Context, cause error) error {
	_, err := model.Query[models.Item]().WhereEq("id", j.ItemID).Update(ctx, db.Values{"processing": false, "preview_error": "Preview unavailable. You can try again."})
	return err
}
