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

// Mockups serves the v0.1 design mockups with fake data. Each route goes away when its real handler lands.
func Mockups(route *routing.Router) {
	for uri, component := range MockupPages {
		route.Get(uri, mockups.Page(component))
	}
}

var MockupPages = map[string]string{
	"/login":                         "Auth/Login",
	"/contacts":                      "Contacts/Index",
	"/contacts/{contact}":            "Contacts/Show",
	"/companies":                     "Companies/Index",
	"/companies/{company}":           "Companies/Show",
	"/lists":                         "Lists/Index",
	"/lists/{list}":                  "Lists/Show",
	"/segments/{segment}/edit":       "Segments/Edit",
	"/campaigns":                     "Campaigns/Index",
	"/campaigns/{campaign}":          "Campaigns/Show",
	"/campaigns/{campaign}/edit":     "Campaigns/Edit",
	"/templates":                     "Templates/Index",
	"/templates/{template}/edit":     "Templates/Edit",
	"/suppressions":                  "Suppressions/Index",
	"/suppressions/{suppression}":    "Suppressions/Show",
	"/subscription-types":            "SubscriptionTypes/Index",
	"/imports":                       "Imports/Index",
	"/webhooks":                      "Webhooks/Index",
	"/webhooks/endpoints/{endpoint}": "WebhookEndpoints/Show",
	"/settings":                      "Settings/General",
	"/settings/users":                "Settings/Users",
	"/settings/sending-domains":      "Settings/SendingDomains",
	"/preferences/{token}":           "Preferences/Show",
}
