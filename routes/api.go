package routes

import (
	"go.laravel.com/config"
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/me"
	"app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Name("api.").
		Middleware(middleware.Authenticate{}, laravelmiddleware.ThrottlePerMinute(120)).
		Group(func(route *routing.Router) {
			route.Get("/me", me.Show).Name("me.show")
		})
}
