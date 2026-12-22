// Package webhooksources adds incoming webhook sources and saves their settings.
package webhooksources

import (
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SourceForm struct {
	Name string `json:"name"`
}

func (f *SourceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Name the system that sends these events."), rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SourceForm]()
	if err != nil {
		return web.Fail(err)
	}

	source := models.WebhookSource{Name: form.Name, Secret: crypt.NewEncrypted(actions.NewWebhookSecret()), Active: true}
	if err := model.Create(r, &source); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

type SettingsForm struct {
	SenderKey *string `json:"sender_key"`
	Active    *bool   `json:"active"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SenderKey, rule.Max(255)))
}

func Update(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.WebhookSource](r, "source")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{}
	title := source.Name + " saved"
	if form.SenderKey != nil {
		values["sender_key"] = nil
		if *form.SenderKey != "" {
			values["sender_key"] = *form.SenderKey
		}
		title = "Signing key saved for " + source.Name
	}
	if form.Active != nil {
		values["active"] = *form.Active
	}
	if err := model.Update(r, &source, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

// Destroy closes the source's URL. The suppressions it added stay, with its name on them.
func Destroy(r *web.Request) *web.Response {
	source, err := model.FromRoute[models.WebhookSource](r, "source")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &source); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": source.Name + " deleted", "color": "success"})

	return web.Back()
}
