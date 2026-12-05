package routes

import (
	"app/handlers/files"
	"app/handlers/itemupdates"
	"app/handlers/library"
	"app/handlers/previews"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	guests := route.Middleware(auth.RedirectIfAuthenticated{})
	guests.Get("/login", sessions.Create).Name("login")
	guests.Post("/login", sessions.Store).Middleware(middleware.ThrottlePerMinute(6))
	guests.Get("/register", registrations.Create).Name("register")
	guests.Post("/register", registrations.Store).Middleware(middleware.ThrottlePerMinute(6))
	signed := route.Middleware(auth.Authenticate{})
	signed.Get("/", library.Index).Name("home")
	signed.Post("/logout", sessions.Destroy).Name("logout")
	signed.Post("/items", library.Store).Name("items.store").Limits(web.Limits{Uploads: 1510 * 1024 * 1024, Files: 10}).Middleware(middleware.ThrottlePerMinute(30))
	signed.Get("/items/updates", itemupdates.Index).Name("items.updates")
	signed.Get("/items/{item}/preview", previews.Show).Name("items.preview")
	signed.Get("/items/{item}", library.Show).Name("items.show")
	signed.Patch("/items/{item}", library.Update).Name("items.update")
	signed.Delete("/items/{item}", library.Destroy).Name("items.destroy")
	signed.Get("/items/{item}/file", files.Show).Name("items.file")
}
