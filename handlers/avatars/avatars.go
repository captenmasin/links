package avatars

import (
	"app/models"
	"app/previews"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(10240)))
}

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	source, err := input.Avatar.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer source.Close()
	data, err := previews.Render(r, source, input.Avatar.ContentType())
	if err != nil || len(data) == 0 {
		return web.Invalid("avatar", "This image could not be read. Choose a JPEG, PNG, GIF, or WebP image.")
	}
	if err := model.Update(r, models.CurrentUser(r), db.Values{"avatar": data}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings").With("status", "Profile photo updated.")
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Avatar == nil || len(*user.Avatar) == 0 {
		return web.Abort(404)
	}
	return web.Text(string(*user.Avatar)).
		WithHeader("Content-Type", "image/jpeg").
		WithHeader("Cache-Control", "private, no-store").
		WithHeader("X-Content-Type-Options", "nosniff")
}

func Destroy(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentUser(r), db.Values{"avatar": nil}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings").With("status", "Profile photo removed.")
}
