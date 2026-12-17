// Package salestemplateshares moves a private sales template into the bank.
package salestemplateshares

import (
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
	if err := actions.ShareSalesTemplate(r, &template, time.Now()); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Shared " + salestemplates.DisplayName(template.Name) + " to the bank", "color": "success"})

	return web.Back()
}
