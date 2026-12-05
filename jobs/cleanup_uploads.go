package jobs

import (
	"app/actions"
	"app/models"
	"context"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"time"
)

func CleanupUploads(ctx context.Context) error {
	for upload, err := range model.Query[models.Upload]().Where("created_at", "<", date.Now(ctx).Add(-24*time.Hour)).LazyByID(ctx, 100) {
		if err != nil {
			return err
		}
		actions.DeleteChunks(ctx, upload.Chunks)
		if err := model.Delete(ctx, &upload); err != nil {
			return err
		}
	}
	return nil
}
