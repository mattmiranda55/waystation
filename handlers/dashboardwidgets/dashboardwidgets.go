// Package dashboardwidgets adds one widget to a dashboard from the analytics page.
package dashboardwidgets

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	dashboard, err := model.FromRoute[models.Dashboard](r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditDashboard(&dashboard)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.WidgetForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !actions.ValidWidget(form.Metric, form.Visualization) {
		return web.Invalid("metric", "Pick a metric and a way to show it from the list.")
	}
	if err := actions.AddWidget(r, &dashboard, form); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Added to " + dashboard.Name, "color": "success"})

	return web.Back()
}
