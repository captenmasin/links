package registrations

import (
	"app/handlers/sessions"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Registration struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *Registration) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(100)), rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()), rule.Field(&f.Password, rule.Required, rule.Min(10), rule.Max(255), rule.Confirmed))
}
func Create(r *web.Request) *web.Response {
	sessions.RememberShare(r)
	return web.View("auth", map[string]any{"AuthPage": true, "Register": true, "Title": "Create account"}).WithHeader("Cache-Control", "no-store")
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}
	password, err := hash.Make(r, f.Password)
	if err != nil {
		return web.Fail(err)
	}
	u := models.User{Name: f.Name, Email: f.Email, Password: password}
	if err := model.Create(r, &u); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &u, false); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntended("/").With("status", "Your library is ready. Save your first item.")
}
