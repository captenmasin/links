package routes

import (
	"app/handlers/aisettings"
	"app/handlers/avatars"
	"app/handlers/completeduploads"
	"app/handlers/downloads"
	"app/handlers/exports"
	"app/handlers/files"
	"app/handlers/forgotpasswords"
	"app/handlers/imports"
	"app/handlers/itemupdates"
	"app/handlers/library"
	"app/handlers/libraryevents"
	"app/handlers/offlineitems"
	"app/handlers/passwordresets"
	"app/handlers/previewretries"
	"app/handlers/previews"
	"app/handlers/readers"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/uploads"
	"app/models"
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
	guests.Get("/forgot-password", forgotpasswords.Create)
	guests.Post("/forgot-password", forgotpasswords.Store).Middleware(middleware.ThrottlePerMinute(5))
	guests.Get("/reset-password/{token}", passwordresets.Create).Name("password.reset")
	guests.Post("/reset-password", passwordresets.Store).Middleware(middleware.ThrottlePerMinute(5))
	signed := route.Middleware(auth.Authenticate{})
	signed.Get("/device-state", offlineitems.Index)
	signed.Get("/downloads", downloads.Index)
	signed.Get("/library/events", libraryevents.Index)
	signed.Get("/settings", settings.Show)
	signed.Patch("/settings/ai", aisettings.Update).Middleware(middleware.ThrottlePerMinute(10))
	signed.Delete("/settings/ai", aisettings.Destroy)
	signed.Get("/settings/avatar", avatars.Show)
	signed.Post("/settings/avatar", avatars.Store).Limits(web.Limits{Uploads: 11 << 20, Files: 1}).Middleware(middleware.ThrottlePerMinute(10))
	signed.Delete("/settings/avatar", avatars.Destroy)
	signed.Get("/settings/export", exports.Show).Middleware(middleware.ThrottlePerMinute(5))
	signed.Post("/settings/imports", imports.Store).Limits(web.Limits{Uploads: 1512 << 20, Files: 1}).Middleware(middleware.ThrottlePerMinute(3))
	signed.Get("/settings/imports/{import}", imports.Show)
	signed.Post("/uploads", uploads.Store).Middleware(middleware.ThrottlePerMinute(30))
	signed.Get("/uploads/{upload}", uploads.Show)
	signed.Patch("/uploads/{upload}", uploads.Update).Limits(web.Limits{Body: models.UploadChunkSize + 1024})
	signed.Post("/uploads/{upload}/complete", completeduploads.Store)
	signed.Get("/items/{item}/offline", offlineitems.Show)
	signed.Get("/items/{item}/read", readers.Show)
	signed.Post("/items/{item}/preview", previewretries.Store).Middleware(middleware.ThrottlePerMinute(6))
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
