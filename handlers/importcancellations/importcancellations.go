// Package importcancellations stops running imports.
package importcancellations

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	imp, err := model.FromRoute[models.Import](r, "import")
	if err != nil {
		return web.Fail(err)
	}

	stopped, err := actions.CancelImport(r, &imp)
	if err != nil {
		return web.Fail(err)
	}

	toast := map[string]string{"title": "Import canceled", "color": "success"}
	if !stopped {
		toast = map[string]string{"title": "This import already finished.", "color": "neutral"}
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
