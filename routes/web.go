package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/companies"
	"app/handlers/contactnotes"
	"app/handlers/contactowners"
	"app/handlers/contacts"
	"app/handlers/mockups"
	"app/handlers/passwords"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/setup"
	"app/handlers/taskcompletions"
	"app/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/setup", setup.Show).Name("setup")
		route.Post("/setup", setup.Store)
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink)
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.Redirect("/contacts")
		}).Name("home")
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Singleton("contact-owner", routing.Singleton{Update: contactowners.Update})
		route.Resource("contacts", routing.Resource{
			Index:   contacts.Index,
			Store:   contacts.Store,
			Show:    contacts.Show,
			Update:  contacts.Update,
			Destroy: contacts.Destroy,
		})
		route.Prefix("/contacts/{contact}").Name("contacts.").Resource("notes", routing.Resource{
			Store: contactnotes.Store,
		})
		route.Prefix("/tasks/{task}").Name("tasks.").Singleton("completion", routing.Singleton{
			Store:   taskcompletions.Store,
			Destroy: taskcompletions.Destroy,
		})

		route.Resource("companies", routing.Resource{
			Index: companies.Index,
			Store: companies.Store,
			Show:  companies.Show,
		})

		route.Middleware(middleware.Admin{}).Group(func(route *routing.Router) {
			route.Singleton("settings", routing.Singleton{Show: settings.Show, Update: settings.Update})
		})
	})

	if cfg.App.Env == config.Local || cfg.App.Env == config.Testing {
		Mockups(route)
	}

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// Mockups serves the design mockups with fake data. Each route goes away when its real handler lands.
func Mockups(route *routing.Router) {
	for uri, component := range MockupPages {
		route.Get(uri, mockups.Page(component))
	}

	// The real 419 page renders before Inertia runs, so it's an HTML view.
	route.Get("/errors/419", func(*web.Request) *web.Response {
		return web.View("errors.419", web.ErrorPage{Status: 419, Title: "Page Expired", Message: "Page Expired"})
	})

	for uri, name := range MockupMails {
		route.Get(uri, mockups.Mail(name))
	}

	route.Get("/mail/reset-password", mockups.ResetPasswordMail)
}

var MockupMails = map[string]string{
	"/mail/invite":               "invite",
	"/mail/mailbox-disconnected": "mailbox-disconnected",
	"/mail/import-finished":      "import-finished",
}

var MockupPages = map[string]string{
	"/invites/{token}":                        "Auth/AcceptInvite",
	"/invites/expired":                        "Auth/AcceptInvite:expired",
	"/errors/403":                             "Error:403",
	"/errors/404":                             "Error:404",
	"/errors/500":                             "Error:500",
	"/errors/503":                             "Error:503",
	"/account":                                "Account/Show",
	"/lists":                                  "Lists/Index",
	"/lists/{list}":                           "Lists/Show",
	"/segments/{segment}/edit":                "Segments/Edit",
	"/sequences":                              "Sequences/Index",
	"/sequences/{sequence}":                   "Sequences/Show",
	"/sequences/{sequence}/edit":              "Sequences/Edit",
	"/tasks":                                  "Tasks/Index",
	"/campaigns":                              "Campaigns/Index",
	"/campaigns/{campaign}":                   "Campaigns/Show",
	"/campaigns/{campaign}/edit":              "Campaigns/Edit",
	"/templates":                              "Templates/Index",
	"/templates/{template}/edit":              "Templates/Edit",
	"/suppressions":                           "Suppressions/Index",
	"/suppressions/{suppression}":             "Suppressions/Show",
	"/settings/users":                         "Settings/Users",
	"/settings/fields":                        "Settings/Fields",
	"/settings/email-sending":                 "Settings/EmailSending",
	"/settings/subscription-types":            "Settings/SubscriptionTypes",
	"/settings/webhooks":                      "Settings/Webhooks",
	"/settings/webhooks/endpoints/{endpoint}": "WebhookEndpoints/Show",
	"/settings/imports":                       "Settings/Imports",
	"/settings/imports/{import}":              "ImportReports/Show",
	"/preferences/{token}":                    "Preferences/Show",
	"/leads":                                  "Leads/Index",
	"/forms":                                  "Forms/Index",
	"/forms/{form}":                           "Forms/Show",
	"/forms/{form}/edit":                      "Forms/Edit",
	"/f/{form}":                               "Forms/Public",
	"/analytics":                              "Analytics/Index",
	"/dashboards":                             "Dashboards/Index",
	"/dashboards/{dashboard}":                 "Dashboards/Show",
	"/settings/branding":                      "Settings/Branding",
	"/settings/lead-routing":                  "Settings/LeadRouting",
	"/settings/slack":                         "Settings/Slack",
	"/settings/embedding":                     "Settings/Embedding",
	"/oauth/authorize":                        "Auth/Authorize",
	"/embed/contacts/{contact}":               "Embed/Contact",
	"/embed/companies/{company}":              "Embed/Company",
	"/embed/dashboards/{dashboard}":           "Embed/Dashboard",
}
