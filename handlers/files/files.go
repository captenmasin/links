package files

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
	if item.Path == nil {
		return web.Abort(404)
	}
	disk := storage.From(r).Disk("local")
	response := web.DiskDownload(disk, *item.Path, *item.OriginalName)
	if item.Previewable() && r.URL.Query().Get("download") != "1" {
		response = web.DiskFile(disk, *item.Path)
	}
	return response.WithHeader("Content-Type", *item.Mime).WithHeader("Cache-Control", "private, no-store").WithHeader("X-Content-Type-Options", "nosniff").WithHeader("Content-Security-Policy", "default-src 'none'; sandbox")
}
