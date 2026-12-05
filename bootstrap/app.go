package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/mails"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support"
	"log/slog"
)

func Options() laravel.Options {
	return laravel.Options{
		Errors: web.Errors{DontFlash: []string{"api_key"}},
		LogHandler: func(next slog.Handler, env *config.Env) (slog.Handler, error) {
			return support.PrivateLogs{Next: next}, nil
		},
		Register: func(app *laravel.Registrar) error {
			env := app.Env()
			app.Mailer("smtp", mails.SMTP{Host: env.String("MAIL_HOST", "127.0.0.1"), Port: env.String("MAIL_PORT", "2525"), Username: env.String("MAIL_USERNAME", ""), Password: env.String("MAIL_PASSWORD", ""), Local: env.String("APP_ENV", "production") == "local"})
			return nil
		},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Proxies = []string{"127.0.0.1", "::1"}
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{EncryptHistory: true, Share: share, ErrorPage: "Error"})

		},
		Views:     resources.Views,
		ViewFuncs: resources.Funcs,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Ticks:     jobs.Ticks(),

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var user any
	if current := models.CurrentUser(r); current != nil {
		user = map[string]any{"id": current.ID, "name": current.Name, "email": current.Email, "avatar_url": current.AvatarURL()}
	}
	return inertia.Props{
		"user":      user,
		"csrf":      inertia.Always(r.Session().Token()),
		"status":    r.Session().Get("status"),
		"signedOut": r.Session().Get("signed_out"),
	}, nil
}
