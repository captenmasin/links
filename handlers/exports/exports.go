package exports

import (
	"app/libraryarchive"
	"app/models"
	"go.laravel.com/web"
	"io"
)

func Show(r *web.Request) *web.Response {
	userID := models.CurrentUser(r).ID
	return web.StreamDownload("stash-library.zip", func(w io.Writer) error { return libraryarchive.Write(r, userID, w) }).WithHeader("Content-Type", "application/zip").WithHeader("Cache-Control", "private, no-store").WithHeader("X-Content-Type-Options", "nosniff")
}
