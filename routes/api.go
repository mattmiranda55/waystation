package routes

import (
	"go.laravel.com/config"
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/api/audiencereports"
	"app/handlers/api/broadcasts"
	"app/handlers/api/companies"
	"app/handlers/api/contactnotes"
	"app/handlers/api/contacts"
	"app/handlers/api/customfields"
	"app/handlers/api/emailreports"
	"app/handlers/api/funnelreports"
	"app/handlers/api/leads"
	"app/handlers/api/listcontacts"
	"app/handlers/api/lists"
	"app/handlers/api/mcpserver"
	"app/handlers/api/me"
	"app/handlers/api/microsoftnotifications"
	"app/handlers/api/notes"
	"app/handlers/api/repreports"
	"app/handlers/api/sequenceenrollments"
	"app/handlers/api/sequences"
	"app/handlers/api/sesevents"
	"app/handlers/api/tags"
	"app/handlers/api/tasks"
	"app/handlers/api/users"
	"app/middleware"
	apidocs "app/resources/api"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/webhooks/ses", sesevents.Store)
	route.Post("/webhooks/microsoft", microsoftnotifications.Store)
	route.Middleware(laravelmiddleware.ThrottlePerMinute(120), middleware.LeadSourceKey{}).Post("/leads", leads.Store).Name("api.leads.store")
	route.Handle("GET /openapi.json", apidocs.Handler())
	route.Handle("GET /docs/{file}", apidocs.Handler())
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

			route.Middleware(middleware.Scope("lists:read")).Resource("lists", routing.Resource{
				Index: lists.Index,
				Show:  lists.Show,
			})
			route.Prefix("/lists/{list}").Name("lists.").Middleware(middleware.Scope("lists:read"), middleware.Scope("contacts:read")).Resource("contacts", routing.Resource{
				Index: listcontacts.Index,
			})
			route.Middleware(middleware.Scope("broadcasts:read")).Resource("broadcasts", routing.Resource{
				Index: broadcasts.Index,
				Show:  broadcasts.Show,
			})
			route.Middleware(middleware.Scope("sequences:read")).Resource("sequences", routing.Resource{
				Index: sequences.Index,
				Show:  sequences.Show,
			})
			route.Prefix("/sequences/{sequence}").Name("sequences.").Middleware(middleware.Scope("sequences:read")).Resource("enrollments", routing.Resource{
				Index: sequenceenrollments.Index,
			})
			route.Prefix("/reports").Middleware(middleware.Scope("reports:read")).Group(func(route *routing.Router) {
				route.Get("/email", emailreports.Show).Name("reports.email")
				route.Get("/audience", audiencereports.Show).Name("reports.audience")
				route.Get("/reps", repreports.Show).Name("reports.rep")
				route.Get("/funnel", funnelreports.Show).Name("reports.funnel")
			})
		})
}
