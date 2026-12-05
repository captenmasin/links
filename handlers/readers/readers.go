package readers

import (
	"app/handlers/library"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"strings"
)

func Show(r *web.Request) *web.Response {
	item, err := library.Owned(r)
	if err != nil {
		return web.Fail(err)
	}
	if item.ArticleText == nil || strings.TrimSpace(*item.ArticleText) == "" {
		return web.Redirect(item.Href())
	}
	if r.PathValue("item") != item.PublicID {
		return web.Redirect(item.ReaderURL())
	}
	return inertia.Render("Reader", inertia.Props{"title": item.Title, "item": library.ItemProps(item), "article": item.ArticleText}).WithHeader("Cache-Control", "private, no-store").WithHeader("Referrer-Policy", "no-referrer")
}
