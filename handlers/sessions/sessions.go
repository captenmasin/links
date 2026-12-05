package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"regexp"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)), rule.Field(&f.Password, rule.Required, rule.Max(255)))
}

func Create(r *web.Request) *web.Response {
	RememberShare(r)
	return inertia.Render("Auth", inertia.Props{"title": "Sign in", "register": false}).WithHeader("Cache-Control", "no-store")
}
func RememberShare(r *web.Request) {
	share := r.URL.Query().Get("share")
	if regexp.MustCompile(`^[a-f0-9-]{36}$`).MatchString(share) {
		r.Session().Put("url.intended", "/?share="+share)
	}
}
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntended("/")
}
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/login").With("signed_out", true).WithHeader("Clear-Site-Data", `"cache", "storage"`)
}
