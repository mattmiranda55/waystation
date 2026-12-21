// Package dashboardcopies duplicates a dashboard into the user's own dashboards.
package dashboardcopies

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	dashboard, err := model.Query[models.Dashboard]().With("widgets").FromRoute(r, "dashboard")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ViewDashboard(&dashboard)); err != nil {
		return web.Fail(err)
	}
	copied, err := actions.DuplicateDashboard(r, &dashboard, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Dashboard duplicated", "description": copied.Name})

	return web.Redirect(fmt.Sprintf("/dashboards/%d", copied.ID))
}
