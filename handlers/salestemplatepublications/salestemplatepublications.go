// Package salestemplatepublications publishes a sales template's draft as its next version.
package salestemplatepublications

import (
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/salestemplates"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	template, err := salestemplates.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateSalesTemplate(&template)); err != nil {
		return web.Fail(err)
	}
	version, err := actions.PublishSalesTemplate(r, &template, models.CurrentUser(r), time.Now())
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": fmt.Sprintf("Published version %d", version.Number), "color": "success"})

	return web.Back()
}
