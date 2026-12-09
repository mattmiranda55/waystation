// Package domainchecks rechecks a sending domain's DNS records with SES on request.
package domainchecks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	domain, err := model.FromRoute[models.SendingDomain](r, "sending_domain")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CheckSendingDomain(r, &domain); err != nil {
		return web.Fail(err)
	}

	title := domain.Domain + " is verified"
	if domain.Status != models.DomainVerified {
		title = "Some records aren't verified yet"
	}
	inertia.Flash(r, "toast", map[string]string{"title": title})

	return web.Back()
}
