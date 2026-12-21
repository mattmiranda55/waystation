// Package dashboardlayouts saves the widgets on a dashboard, in order.
package dashboardlayouts

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Layout struct {
	Widgets []actions.WidgetForm `json:"widgets"`
}

func (f *Layout) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Widgets, rule.Max(40)),
	)
}

func Update(r *web.Request) *web.Response {
	dashboard, err := model.FromRoute[models.Dashboard](r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EditDashboard(&dashboard)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Layout]()
	if err != nil {
		return web.Fail(err)
	}
	for _, widget := range form.Widgets {
		if !actions.ValidWidget(widget.Metric, widget.Visualization) {
			return web.Invalid("widgets", "Pick a metric and a way to show it from the list.")
		}
	}
	if err := actions.SaveLayout(r, &dashboard, form.Widgets); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Dashboard saved", "color": "success"})

	return web.Back()
}
