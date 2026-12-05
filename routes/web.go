package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/mockups"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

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

	route.Post("/logout", func(*web.Request) *web.Response {
		return web.Redirect("/login")
	})
}

var MockupPages = map[string]string{
	"/login":                       "Auth/Login",
	"/account":                     "Account/Show",
	"/contacts":                    "Contacts/Index",
	"/contacts/{contact}":          "Contacts/Show",
	"/companies":                   "Companies/Index",
	"/companies/{company}":         "Companies/Show",
	"/lists":                       "Lists/Index",
	"/lists/{list}":                "Lists/Show",
	"/segments/{segment}/edit":     "Segments/Edit",
	"/sequences":                   "Sequences/Index",
	"/sequences/{sequence}":        "Sequences/Show",
	"/sequences/{sequence}/edit":   "Sequences/Edit",
	"/tasks":                       "Tasks/Index",
	"/campaigns":                   "Campaigns/Index",
	"/campaigns/{campaign}":        "Campaigns/Show",
	"/campaigns/{campaign}/edit":   "Campaigns/Edit",
	"/templates":                   "Templates/Index",
	"/templates/{template}/edit":   "Templates/Edit",
	"/suppressions":                "Suppressions/Index",
	"/suppressions/{suppression}":  "Suppressions/Show",
	"/settings":                    "Settings/General",
	"/settings/users":              "Settings/Users",
	"/settings/email-sending":      "Settings/EmailSending",
	"/settings/subscription-types": "Settings/SubscriptionTypes",
	"/settings/webhooks":           "Settings/Webhooks",
	"/settings/webhooks/endpoints/{endpoint}": "WebhookEndpoints/Show",
	"/settings/imports":                       "Settings/Imports",
	"/preferences/{token}":                    "Preferences/Show",
}
