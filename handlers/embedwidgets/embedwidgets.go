// Package embedwidgets shows one dashboard widget inside another app.
package embedwidgets

import (
	"strconv"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/embeddashboards"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	dashboard, err := embeddashboards.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	id := r.PathValue("widget")
	for _, widget := range dashboard.Widgets {
		if strconv.FormatInt(widget.ID, 10) == id {
			return embeddashboards.Render(r, &dashboard, []models.DashboardWidget{widget}, true)
		}
	}

	return web.Fail(&actions.EmbedRefusal{Message: "This widget is no longer on the dashboard. Ask the dashboard owner for a new embed code."})
}
