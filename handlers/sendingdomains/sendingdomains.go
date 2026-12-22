package sendingdomains

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type DomainForm struct {
	Domain string `json:"domain" transform:"lowercase"`
}

func (f *DomainForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Domain,
			rule.Message(rule.Required, "Enter a domain such as mail.example.com."),
			rule.Regex(`(?i)^([a-z0-9-]+\.)+[a-z]{2,}$`).Message("Enter a domain such as mail.example.com."),
			rule.Max(253),
			rule.Unique("sending_domains", "domain").Message("That domain is already added."),
		),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[DomainForm]()
	if err != nil {
		return web.Fail(err)
	}

	domain, err := actions.AddSendingDomain(r, form.Domain)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"title":       domain.Domain + " added",
		"description": "Add the DNS records shown to verify it.",
		"color":       "success",
	})

	return web.Redirect(fmt.Sprintf("/settings/email-sending?domain=%d", domain.ID))
}

func Destroy(r *web.Request) *web.Response {
	domain, err := model.FromRoute[models.SendingDomain](r, "sending_domain")
	if err != nil {
		return web.Fail(err)
	}

	reason, err := actions.SendingDomainInUse(r, domain.Domain)
	if err != nil {
		return web.Fail(err)
	}
	if reason != "" {
		inertia.Flash(r, "toast", map[string]string{"title": domain.Domain + " wasn't removed", "description": reason, "color": "error"})
		return web.Back()
	}

	if err := actions.RemoveSendingDomain(r, &domain); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": domain.Domain + " removed", "color": "success"})

	return web.Redirect("/settings/email-sending")
}
