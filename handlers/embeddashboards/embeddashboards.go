// Package embeddashboards shows a dashboard inside another app.
package embeddashboards

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/analytics"
	"app/models"
)

var rangeLabels = map[string]string{"30d": "Last 30 days", "90d": "Last 90 days", "12m": "Last 12 months"}

func Show(r *web.Request) *web.Response {
	dashboard, err := Find(r)
	if err != nil {
		return web.Fail(err)
	}

	return Render(r, &dashboard, dashboard.Widgets, false)
}

// Find loads the route's dashboard if the embed may show it: one the token's user can see, or one shared with
// everyone for a read-only token.
func Find(r *web.Request) (models.Dashboard, error) {
	dashboard, err := model.Query[models.Dashboard]().With("widgets").FromRoute(r, "dashboard")
	if err != nil {
		return dashboard, err
	}
	actions.SortWidgets(&dashboard)
	if models.CurrentUser(r) == nil {
		if dashboard.Sharing != models.SharedWithEveryone {
			return dashboard, &actions.EmbedRefusal{Message: "Read-only views only show dashboards shared with everyone."}
		}

		return dashboard, nil
	}

	return dashboard, auth.Authorize(r, models.ViewDashboard(&dashboard))
}

// Render shows the widgets with the metrics for the requested range, 30 days unless the URL asks for another.
func Render(r *web.Request, dashboard *models.Dashboard, widgets []models.DashboardWidget, single bool) *web.Response {
	filters, err := r.Query[analytics.Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Range == "" {
		filters.Range = "30d"
	}
	period, err := actions.AnalyticsPeriod(r, filters.Range)
	if err != nil {
		return web.Fail(err)
	}
	metrics, err := actions.WidgetMetrics(r, period, widgets)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Embed/Dashboard", inertia.Props{
		"dashboard":  map[string]any{"id": dashboard.ID, "name": dashboard.Name},
		"rangeLabel": rangeLabels[filters.Range],
		"widgets":    widgets,
		"metrics":    metrics,
		"single":     single,
	})
}
