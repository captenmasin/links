package completeduploads

import (
	"app/actions"
	"app/handlers/uploads"
	"app/jobs"
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Category *string  `json:"category"`
	Tags     []string `json:"tags"`
	Title    *string  `json:"title"`
	Notes    *string  `json:"notes"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Category, rule.Max(models.MaxCategoryLength)), rule.Field(&f.Tags, rule.Max(models.MaxTags), rule.Each(rule.Max(models.MaxTagLength))), rule.Field(&f.Title, rule.Max(255)), rule.Field(&f.Notes, rule.Max(10000)))
}
func Store(r *web.Request) *web.Response {
	upload, err := uploads.Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	if upload.ItemID != nil {
		return web.JSON(map[string]any{"id": *upload.ItemID, "message": "Already saved."})
	}
	if upload.Offset != upload.Size {
		return web.Invalid("files", "Finish uploading this file before saving it.")
	}
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	source, err := actions.JoinFiles(r, upload.Chunks)
	if err != nil {
		return web.Fail(err)
	}
	defer source.Close()
	item, err := actions.PrepareFile(r, upload.UserID, upload.Name, upload.Size, source)
	if err != nil {
		return web.Fail(err)
	}
	preparedPath := *item.Path
	if f.Title != nil {
		item.Title = *f.Title
		item.TitleCustom = true
	}
	item.Notes = f.Notes
	item.Category = models.CleanCategory(f.Category)
	item.CategoryKey = models.CategoryKey(item.Category)
	item.Tags = db.NewJSON(models.CleanTags(f.Tags))
	created := false
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		created, err = actions.CreateFile(ctx, &item)
		if err != nil {
			return err
		}
		if _, err := model.Query[models.Upload]().WhereEq("id", upload.ID).Update(ctx, db.Values{"item_id": item.ID}); err != nil {
			return err
		}
		if created {
			_, err = queue.OnConnection("database").Dispatch(ctx, jobs.ProcessItem{ItemID: item.ID})
		}
		return err
	})
	if err != nil {
		_ = storage.From(r).Disk("local").Delete(context.WithoutCancel(r), preparedPath)
		return web.Fail(err)
	}
	actions.DeleteChunks(context.WithoutCancel(r), upload.Chunks)
	message := "Saved to your library."
	if !created {
		message = "Already saved."
	}
	r.Session().Flash("status", message)
	return web.Created(map[string]any{"id": item.ID, "message": message})
}
