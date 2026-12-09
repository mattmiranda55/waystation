// Package hubspotimports starts imports from a HubSpot account.
package hubspotimports

import (
	"errors"

	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type HubSpotForm struct {
	Token string   `json:"token"`
	Parts []string `json:"parts"`
}

func (f *HubSpotForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Message(rule.Required, "Paste the access token from your HubSpot private app."), rule.Max(500)),
		rule.Field(&f.Parts, rule.Message(rule.Required, "Pick at least one thing to import."), rule.Each(rule.In(actions.HubSpotParts...))),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[HubSpotForm]()
	if err != nil {
		return web.Fail(err)
	}

	name, err := actions.HubSpotAccount(r, form.Token)
	if problem, ok := errors.AsType[*actions.ImportProblem](err); ok {
		return web.Fail(actions.Invalid("token", problem.Message))
	}
	if err != nil {
		return web.Fail(actions.Invalid("token", "HubSpot couldn't be reached. Try again in a minute."))
	}

	user := models.CurrentUser(r)
	imp := models.Import{
		Source:      models.HubSpotImport,
		Name:        name,
		UserID:      &user.ID,
		Credentials: new(crypt.NewEncrypted(form.Token)),
	}
	imp.Options.V = models.ImportOptions{Parts: form.Parts, UpdateExisting: true}
	if err := actions.StartImport(r, &imp); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "HubSpot import started", "color": "success"})

	return web.Back()
}
