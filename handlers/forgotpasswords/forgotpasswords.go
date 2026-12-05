package forgotpasswords

import (
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)))
}
func Create(r *web.Request) *web.Response {
	return inertia.Render("Password", inertia.Props{"title": "Reset password", "reset": false}).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, f.Email); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/forgot-password").With("status", "If that email has an account, a reset link will arrive shortly.")
}
