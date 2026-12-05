package imports

import (
	"app/jobs"
	"app/libraryarchive"
	"app/models"
	"context"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Archive *web.Upload `json:"archive"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Archive, rule.Required, rule.File, rule.Max(libraryarchive.MaxArchiveSize/1024), rule.Extensions("zip")))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	active, err := model.Query[models.LibraryImport]().WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("status", "pending").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if active {
		return web.Invalid("archive", "Wait for your current import to finish.")
	}
	disk := storage.From(r).Disk("local")
	path, err := f.Archive.Store(r, disk, fmt.Sprintf("imports/%d", models.CurrentUser(r).ID))
	if err != nil {
		return web.Fail(err)
	}
	transfer := models.LibraryImport{UserID: models.CurrentUser(r).ID, Path: path, Status: "pending"}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &transfer); err != nil {
			return err
		}
		_, err := queue.OnConnection("database").Dispatch(ctx, jobs.ImportLibrary{ImportID: transfer.ID})
		return err
	})
	if err != nil {
		_ = disk.Delete(r, path)
		return web.Fail(err)
	}
	if r.ExpectsJSON() {
		return web.Created(transfer)
	}
	return web.Redirect("/settings").With("status", "Import started.")
}
func Show(r *web.Request) *web.Response {
	transfer, err := model.Query[models.LibraryImport]().WhereEq("user_id", models.CurrentUser(r).ID).Find(r, r.PathValue("import"))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(transfer).WithHeader("Cache-Control", "private, no-store")
}
