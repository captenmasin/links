package settings

import (
	"app/models"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	imports, err := model.Query[models.LibraryImport]().WhereEq("user_id", models.CurrentUser(r).ID).OrderByDesc("id").Limit(1).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	return inertia.Render("Settings", inertia.Props{"title": "Settings", "imports": imports, "ai": map[string]any{
		"enabled": user.AIEnabled, "has_key": user.AIAPIKey != nil, "model": user.AIModel,
	}}).WithHeader("Cache-Control", "private, no-store")
}
