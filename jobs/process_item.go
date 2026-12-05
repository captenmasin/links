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
		return queueOrganisation(ctx, item)
	}
	if err := actions.ProcessItem(ctx, item); err != nil {
		return err
	}
	return queueOrganisation(ctx, item)
}

func (j ProcessItem) Failed(ctx context.Context, cause error) error {
	_, err := model.Query[models.Item]().WhereEq("id", j.ItemID).Update(ctx, db.Values{"processing": false, "preview_error": "Preview unavailable. You can try again."})
	if err == nil {
		item, findErr := model.Find[models.Item](ctx, j.ItemID)
		if db.IsNotFound(findErr) {
			return nil
		}
		if findErr != nil {
			return findErr
		}
		err = queueOrganisation(ctx, item)
	}
	return err
}

func queueOrganisation(ctx context.Context, item models.Item) error {
	enabled, err := model.Query[models.User]().WhereEq("id", item.UserID).WhereEq("ai_enabled", true).WhereNotNull("ai_api_key").Exists(ctx)
	if err != nil || !enabled {
		return err
	}
	_, err = queue.OnConnection("database").Dispatch(ctx, OrganiseItem{ItemID: item.ID})
	return err
}
