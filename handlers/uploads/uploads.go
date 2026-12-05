package uploads

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"io"
	"strconv"
	"time"

	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)), rule.Field(&f.Size, rule.Required, rule.Min(1), rule.Max(models.MaxUploadSize)))
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if !models.AcceptsUpload(f.Name) {
		return web.Invalid("name", "Choose a supported image, video, document or archive.")
	}
	count, err := model.Query[models.Upload]().WhereEq("user_id", models.CurrentUser(r).ID).WhereNull("item_id").Where("created_at", ">", date.Now(r).Add(-24*time.Hour)).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if count >= 20 {
		return web.Invalid("files", "Finish your pending uploads before starting more.")
	}
	upload := models.Upload{UserID: models.CurrentUser(r).ID, Key: str.Random(40), Name: f.Name, Size: f.Size, Chunks: "[]"}
	if err := model.Create(r, &upload); err != nil {
		return web.Fail(err)
	}
	return web.Created(upload).WithHeader("Cache-Control", "private, no-store")
}
func Owned(r *web.Request) (models.Upload, error) {
	return model.Query[models.Upload]().WhereEq("user_id", models.CurrentUser(r).ID).WhereEq("key", r.PathValue("upload")).Where("created_at", ">", date.Now(r).Add(-24*time.Hour)).First(r)
}
func Show(r *web.Request) *web.Response {
	upload, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(upload).WithHeader("Cache-Control", "private, no-store")
}
func Update(r *web.Request) *web.Response {
	upload, err := Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	offset, err := strconv.ParseInt(r.Header.Get("Upload-Offset"), 10, 64)
	if err != nil || offset != upload.Offset || upload.ItemID != nil {
		return web.JSON(map[string]any{"message": "Upload position changed.", "offset": upload.Offset}).WithStatus(409)
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, models.UploadChunkSize+1))
	if err != nil {
		return web.Fail(err)
	}
	if len(data) == 0 || int64(len(data)) > models.UploadChunkSize || upload.Offset+int64(len(data)) > upload.Size {
		return web.Invalid("files", "Invalid upload chunk.")
	}
	path := fmt.Sprintf("uploads/%d/%s/%s", upload.UserID, upload.Key, str.Random(32))
	disk := storage.From(r).Disk("local")
	if err := disk.WriteStream(r, path, bytes.NewReader(data)); err != nil {
		return web.Fail(err)
	}
	var chunks []string
	if err := json.Unmarshal([]byte(upload.Chunks), &chunks); err != nil {
		_ = disk.Delete(r, path)
		return web.Fail(err)
	}
	chunks = append(chunks, path)
	encoded, _ := json.Marshal(chunks)
	updated, err := model.Query[models.Upload]().WhereEq("id", upload.ID).WhereEq("offset", offset).WhereNull("item_id").Update(r, db.Values{"offset": offset + int64(len(data)), "chunks": string(encoded)})
	if err != nil || updated == 0 {
		_ = disk.Delete(r, path)
		if err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]string{"message": "Upload position changed."}).WithStatus(409)
	}
	return web.JSON(map[string]int64{"offset": offset + int64(len(data))}).WithHeader("Cache-Control", "private, no-store")
}
