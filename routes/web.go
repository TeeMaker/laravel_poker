package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/tables"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/tables/{id}", tables.Show).Name("tables.show")
		route.Post("/tables/{id}/bet", tables.Bet).Name("tables.bet")
		route.Post("/tables/{id}/sit", tables.Sit).Name("tables.sit")
		route.Post("/tables/{id}/fold", tables.Fold).Name("tables.fold")
		route.Post("/tables/{id}/check", tables.Check).Name("tables.check")
		route.Post("/tables/{id}/call", tables.Call).Name("tables.call")
		route.Post("/tables/{id}/sitout", tables.SitOut).Name("tables.sitout")
		route.Post("/tables/{id}/comeback", tables.ComeBack).Name("tables.comeback")
		route.Post("/tables/{id}/leave", tables.Leave).Name("tables.leave")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
