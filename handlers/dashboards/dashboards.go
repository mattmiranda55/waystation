// Package dashboards lists, creates, shows, renames and deletes analytics dashboards.
package dashboards

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/analytics"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	mine, shared, err := actions.VisibleDashboards(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboards/Index", inertia.Props{"mine": mine, "shared": shared})
}

type NewDashboard struct {
	Name string `json:"name"`
}

func (f *NewDashboard) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name for the dashboard."), rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewDashboard]()
	if err != nil {
		return web.Fail(err)
	}
	dashboard := models.Dashboard{OwnerID: models.CurrentUser(r).ID, Name: form.Name, Sharing: models.SharedPrivately}
	if err := model.Create(r, &dashboard); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/dashboards/%d", dashboard.ID))
}

func Show(r *web.Request) *web.Response {
	dashboard, err := model.Query[models.Dashboard]().With("owner", "widgets").FromRoute(r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewDashboard(&dashboard)); err != nil {
		return web.Fail(err)
	}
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
	user := models.CurrentUser(r)
	var metrics []actions.Metric
	if dashboard.OwnerID == user.ID {
		metrics, err = actions.DashboardMetrics(r, period)
	} else {
		metrics, err = actions.WidgetMetrics(r, period, dashboard.Widgets)
	}
	if err != nil {
		return web.Fail(err)
	}
	teams := []actions.ChartTeam{}
	canShare, err := auth.Allows(r, user, models.ShareDashboard(&dashboard))
	if err != nil {
		return web.Fail(err)
	}
	if canShare {
		if teams, err = actions.ShareableTeams(r, user); err != nil {
			return web.Fail(err)
		}
	}
	allTeams, _, err := actions.Teams(r)
	if err != nil {
		return web.Fail(err)
	}
	names := map[int64]string{}
	for _, team := range allTeams {
		names[team.ID] = team.Name
	}
	actions.SortWidgets(&dashboard)
	summary := actions.Summarize(&dashboard, names)

	return inertia.Render("Dashboards/Show", inertia.Props{
		"dashboard": map[string]any{
			"id": summary.ID, "name": summary.Name, "owner": summary.Owner, "sharing": summary.Sharing, "team": summary.Team,
			"updated_at": summary.UpdatedAt, "can_edit": dashboard.OwnerID == user.ID, "can_share": canShare,
		},
		"filters":  map[string]string{"range": filters.Range},
		"teams":    teams,
		"widgets":  dashboard.Widgets,
		"metrics":  metrics,
		"embedUrl": urls.To(r, fmt.Sprintf("/embed/dashboards/%d", dashboard.ID)),
	})
}

func Destroy(r *web.Request) *web.Response {
	dashboard, err := model.FromRoute[models.Dashboard](r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditDashboard(&dashboard)); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &dashboard); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Dashboard deleted", "description": dashboard.Name})

	return web.Redirect("/dashboards")
}

// Update renames the dashboard.
func Update(r *web.Request) *web.Response {
	dashboard, err := model.FromRoute[models.Dashboard](r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditDashboard(&dashboard)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewDashboard]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &dashboard, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Dashboard renamed", "color": "success"})

	return web.Back()
}
