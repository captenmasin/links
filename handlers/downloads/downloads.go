package downloads

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("Offline", inertia.Props{"title": "Downloaded items"}).WithHeader("Cache-Control", "private, no-store")
}
