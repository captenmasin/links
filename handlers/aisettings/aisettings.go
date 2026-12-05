package aisettings

import (
	"app/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Input struct {
	APIKey  *string `json:"api_key"`
	Model   string  `json:"model"`
	Enabled bool    `json:"enabled"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.APIKey, rule.Max(512), rule.Regex(`^\S+$`)),
		rule.Field(&f.Model, rule.Required, rule.Max(100), rule.Regex(`^[a-zA-Z0-9._:-]+$`)),
	)
}

func Update(r *web.Request) *web.Response {
	f, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if f.Enabled && f.APIKey == nil && user.AIAPIKey == nil {
		return web.Invalid("api_key", "Add an OpenAI API key to enable automatic organisation.")
	}
	values := db.Values{"ai_model": f.Model, "ai_enabled": f.Enabled}
	if f.APIKey != nil {
		values["ai_api_key"] = *f.APIKey
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings").With("status", "AI settings saved.")
}

func Destroy(r *web.Request) *web.Response {
	if err := model.Update(r, models.CurrentUser(r), db.Values{"ai_api_key": nil, "ai_enabled": false}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings").With("status", "API key removed.")
}
