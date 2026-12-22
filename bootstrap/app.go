package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	laravelmiddleware "go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:       routes.Web,
			API:       routes.API,
			APIPrefix: "/api/v1",
			Channels:  routes.Channels,
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// The proxies in deploy/ run on the same server as Waystation.
			m.Proxies = []string{"127.0.0.1/32", "::1/128"}

			// MCP clients that run in a browser discover and sign in to the OAuth server from other origins.
			m.Replace(laravelmiddleware.HandleCORS{
				Paths:          []string{"api/*", ".well-known/oauth-*", "oauth/token", "oauth/register", "oauth/revoke"},
				ExposedHeaders: []string{"WWW-Authenticate"},
			})

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,
		ViewFuncs: func(ctx context.Context) template.FuncMap {
			return template.FuncMap{"brand": func() (actions.Brand, error) { return actions.CurrentBrand(ctx) }}
		},

		Drivers:    []db.Driver{postgres.Driver, mysql.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:     commands.All,
		Schedule:     commands.Schedule,
		Listeners:    listeners.All,
		Jobs:         jobs.All,
		SlackActions: jobs.SlackActions,

		Services: laravel.BuildServices(services.New),
		Users:    []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	brand, err := actions.CurrentBrand(r)
	if err != nil {
		return nil, err
	}

	// Embedded views run without a session or a signed-in user.
	var status any
	var user *models.User
	var unread int
	if r.HasSession() {
		status = r.Session().Get("status")
		user = models.CurrentUser(r)
	}
	if user != nil {
		unread, err = db.Table("user_notifications").WhereEq("user_id", user.ID).WhereNull("read_at").Count(r)
		if err != nil {
			return nil, err
		}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": status,
		"auth":   inertia.Props{"user": user},
		"brand":  brand,
		"unread": unread,
	}, nil
}
