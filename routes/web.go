package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/admin"
	"app/handlers/admincards"
	"app/handlers/admindashboards"
	"app/handlers/adminsessions"
	"app/handlers/adminusers"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	guest := route.Middleware(auth.RedirectIfAuthenticated{})
	guest.Get("/login", adminsessions.Create).Name("login")
	guest.Post("/login", adminsessions.Store).
		Middleware(middleware.ThrottlePerMinute(20).WithBucket("admin-login"))

	route.Post("/logout", adminsessions.Destroy).
		Middleware(auth.Authenticate{}).
		Name("logout")

	adminGroup := route.Prefix("/admin").
		Middleware(auth.Authenticate{}, admin.EnsureAdmin{})

	adminGroup.Get("/", admindashboards.Show).Name("dashboard")

	adminGroup.Get("/cards", admincards.Index).Name("admin.cards.index")
	adminGroup.Post("/cards", admincards.Store)
	adminGroup.Patch("/cards/{card}", admincards.Update)
	adminGroup.Delete("/cards/{card}", admincards.Destroy)

	adminGroup.Get("/users", adminusers.Index).Name("admin.users.index")
	adminGroup.Patch("/users/{user}", adminusers.Update)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
