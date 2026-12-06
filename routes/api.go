package routes

import (
	"go.laravel.com/config"
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/companies"
	"app/handlers/contacts"
	"app/handlers/me"
	"app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Name("api.").
		Middleware(middleware.Authenticate{}, laravelmiddleware.ThrottlePerMinute(120)).
		Group(func(route *routing.Router) {
			route.Get("/me", me.Show).Name("me.show")

			route.Middleware(middleware.Scope("contacts:read")).Resource("contacts", routing.Resource{
				Index: contacts.Index,
				Show:  contacts.Show,
			})
			route.Middleware(middleware.Scope("contacts:write")).Resource("contacts", routing.Resource{
				Store:   contacts.Store,
				Update:  contacts.Update,
				Destroy: contacts.Destroy,
			})

			route.Middleware(middleware.Scope("companies:read")).Resource("companies", routing.Resource{
				Index: companies.Index,
				Show:  companies.Show,
			})
			route.Middleware(middleware.Scope("companies:write")).Resource("companies", routing.Resource{
				Store:   companies.Store,
				Update:  companies.Update,
				Destroy: companies.Destroy,
			})
		})
}
