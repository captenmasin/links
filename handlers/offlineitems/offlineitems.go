package offlineitems

import (
	"app/handlers/library"
	"app/models"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	item, err := library.Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	preview, file := "", ""
	if item.PreviewPath != nil {
		preview = item.PreviewURL()
	}
	if item.Path != nil {
		file = item.FileURL()
	}
	return web.JSON(map[string]any{"href": item.Href(), "category": item.Category, "tags": models.CleanTags(item.Tags.V), "created_at": item.CreatedAt, "id": item.ID, "owner": models.CurrentUser(r).ID, "title": item.Title, "url": item.URL, "source": item.Source(), "type": item.Type, "article": item.ArticleText, "preview_url": preview, "file_url": file, "mime": item.Mime, "name": item.OriginalName, "size": item.Size}).WithHeader("Cache-Control", "private, no-store")
}

func Index(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"owner": models.CurrentUser(r).ID}).WithHeader("Cache-Control", "private, no-store")
}
