package routes

import (
	"go.laravel.com/config"
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/apispec"
	"app/handlers/companies"
	"app/handlers/contactnotes"
	"app/handlers/contacts"
	"app/handlers/customfields"
	"app/handlers/mcpserver"
	"app/handlers/me"
	"app/handlers/notes"
	"app/handlers/tags"
	"app/handlers/tasks"
	"app/handlers/users"
	"app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/openapi.json", apispec.Show).Name("api.openapi.show")
	route.Get("/docs/{file}", apispec.Docs).Name("api.docs.show")
	route.Middleware(middleware.Authenticate{}).Handle("/mcp", mcpserver.Handler()).Name("api.mcp")

	route.Name("api.").
		Middleware(middleware.Authenticate{}, laravelmiddleware.ThrottlePerMinute(120)).
		Group(func(route *routing.Router) {
			route.Get("/me", me.Show).Name("me.show")

			route.Resource("users", routing.Resource{
				Index: users.Index,
				Show:  users.Show,
			})
			route.Resource("tags", routing.Resource{
				Index: tags.Index,
			})
			route.Resource("custom-fields", routing.Resource{
				Index: customfields.Index,
			})

			route.Middleware(middleware.Scope("contacts:read")).Resource("contacts", routing.Resource{
				Index: contacts.Index,
				Show:  contacts.Show,
			})
			route.Middleware(middleware.Scope("contacts:write")).Resource("contacts", routing.Resource{
				Store:   contacts.Store,
				Update:  contacts.Update,
				Destroy: contacts.Destroy,
			})

			route.Prefix("/contacts/{contact}").Name("contacts.").Middleware(middleware.Scope("contacts:read")).Resource("notes", routing.Resource{
				Index: contactnotes.Index,
			})
			route.Prefix("/contacts/{contact}").Name("contacts.").Middleware(middleware.Scope("notes:write")).Resource("notes", routing.Resource{
				Store: contactnotes.Store,
			})
			route.Middleware(middleware.Scope("contacts:read")).Resource("notes", routing.Resource{
				Show: notes.Show,
			})
			route.Middleware(middleware.Scope("notes:write")).Resource("notes", routing.Resource{
				Update:  notes.Update,
				Destroy: notes.Destroy,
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

			route.Middleware(middleware.Scope("tasks:read")).Resource("tasks", routing.Resource{
				Index: tasks.Index,
				Show:  tasks.Show,
			})
			route.Middleware(middleware.Scope("tasks:write")).Resource("tasks", routing.Resource{
				Store:   tasks.Store,
				Update:  tasks.Update,
				Destroy: tasks.Destroy,
			})
		})
}
