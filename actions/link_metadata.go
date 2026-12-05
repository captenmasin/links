package actions

import (
	"bytes"
	"context"
	"fmt"

	"app/models"
	"app/previews"
	"app/services"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/str"
)

func ProcessItem(ctx context.Context, item models.Item) error {
	disk := storage.From(ctx).Disk("local")
	values := db.Values{"processing": false, "preview_error": nil}
	title := ""
	var thumbnail []byte
	if item.URL != nil {
		metadata, err := services.From(ctx).LinkMetadata.Fetch(ctx, *item.URL)
		if err != nil {
			return err
		}
		title = metadata.Title
		for column, text := range map[string]string{"description": metadata.Description, "site_name": metadata.SiteName, "article_text": metadata.ArticleText} {
			values[column] = nil
			if text != "" {
				values[column] = text
			}
		}
		if len(metadata.Image) > 0 {
			thumbnail, _ = previews.Render(ctx, bytes.NewReader(metadata.Image), metadata.ImageType)
		}
	} else if item.Path != nil && item.Mime != nil {
		file, err := disk.ReadStream(ctx, *item.Path)
		if err != nil {
			return err
		}
		thumbnail, err = previews.Render(ctx, file, *item.Mime)
		file.Close()
		if err != nil {
			return err
		}
	}
	path := ""
	if len(thumbnail) > 0 {
		path = fmt.Sprintf("items/%d/previews/%s.jpg", item.UserID, str.Random(40))
		if err := disk.Put(ctx, path, thumbnail); err != nil {
			return err
		}
		values["preview_path"], values["preview_mime"] = path, "image/jpeg"
	}
	var updated int64
	err := db.Transaction(ctx, func(ctx context.Context) (err error) {
		updated, err = model.Query[models.Item]().WhereEq("id", item.ID).WhereEq("processing", true).Update(ctx, values)
		if err != nil || updated == 0 {
			return err
		}
		if title != "" {
			_, err = model.Query[models.Item]().WhereEq("id", item.ID).WhereEq("title_custom", false).Update(ctx, db.Values{"title": title})
		}
		return err
	})
	if err != nil || updated == 0 {
		if path != "" {
			_ = disk.Delete(context.WithoutCancel(ctx), path)
		}
		return err
	}
	if path != "" && item.PreviewPath != nil {
		_ = disk.Delete(ctx, *item.PreviewPath)
	}
	return nil
}
