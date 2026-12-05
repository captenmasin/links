package passwordresets

import (
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	Token    string `json:"token"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Token, rule.Required, rule.Max(255)), rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)), rule.Field(&f.Password, rule.Required, rule.Min(10), rule.Max(255), hash.Password, rule.Confirmed))
}
func Create(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Password", inertia.Props{"title": "Reset password", "reset": true, "expired": user == nil, "token": token, "email": email}).WithHeader("Cache-Control", "no-store").WithHeader("Referrer-Policy", "no-referrer")
}
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[models.User](r, f.Email, f.Token, f.Password); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/login").With("status", "Password reset. Sign in with your new password.")
}
