package previews

import (
	"app/handlers/library"
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	item, err := library.Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	if item.PreviewPath == nil || item.PreviewMime == nil {
		return web.Abort(404)
	}
	return web.DiskFile(storage.From(r).Disk("local"), *item.PreviewPath).
		WithHeader("Content-Type", *item.PreviewMime).
		WithHeader("Cache-Control", "private, no-store").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Content-Security-Policy", "default-src 'none'; sandbox")
}
