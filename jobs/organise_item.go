package jobs

import (
	"context"
	"fmt"
	"time"

	"app/actions"
	"app/models"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
)

type OrganiseItem struct{ ItemID int64 }

func (OrganiseItem) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{time.Minute, 5 * time.Minute}, Timeout: 40 * time.Second}
}

func (j OrganiseItem) Middleware() []queue.Middleware {
	return []queue.Middleware{func(ctx context.Context, next func(context.Context) error) error {
		acquired, err := cache.Lock(fmt.Sprintf("organise-item:%d", j.ItemID), time.Minute).Run(ctx, next)
		if err != nil {
			return err
		}
		if !acquired {
			return queue.Release(5 * time.Second)
		}
		return nil
	}}
}

func (j OrganiseItem) Handle(ctx context.Context) error {
	item, err := model.Find[models.Item](ctx, j.ItemID)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if item.LabelsEdited || item.AIOrganised || item.Processing || (item.Category != nil && len(item.Tags.V) > 0) {
		return nil
	}
	user, err := model.Find[models.User](ctx, item.UserID)
	if err != nil {
		return err
	}
	if !user.AIEnabled || user.AIAPIKey == nil {
		return nil
	}
	return actions.OrganiseItem(ctx, item, user)
}

func (j OrganiseItem) Failed(ctx context.Context, cause error) error {
	_, err := model.Query[models.Item]().WhereEq("id", j.ItemID).WhereEq("ai_organised", false).WhereEq("labels_edited", false).
		Update(ctx, db.Values{"ai_error": "Could not auto-organise this item. Check your OpenAI key, model and API balance in Settings, then refresh the preview to retry."})
	return err
}
