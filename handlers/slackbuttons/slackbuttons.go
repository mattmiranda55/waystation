// Package slackbuttons turns each kind of Slack message button on or off.
package slackbuttons

import (
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var labels = map[string]string{
	models.ClaimLeadAction:    "Claim lead",
	models.AssignLeadAction:   "Assign lead",
	models.CompleteTaskAction: "Complete task",
	models.EnrollAction:       "Enroll in sequence",
}

type ButtonForm struct {
	Key     string `json:"key"`
	Enabled bool   `json:"enabled"`
}

func (f *ButtonForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.In(models.ClaimLeadAction, models.AssignLeadAction, models.CompleteTaskAction, models.EnrollAction)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ButtonForm]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	enabled := slices.DeleteFunc(slices.Clone(settings.SlackActions.V), func(key string) bool { return key == form.Key })
	if form.Enabled {
		enabled = append(enabled, form.Key)
	}
	_, err = model.Query[models.Settings]().WhereEq("id", settings.ID).Update(r, db.Values{"slack_actions": db.NewJSON(enabled)})
	if err != nil {
		return web.Fail(err)
	}

	state := "off"
	if form.Enabled {
		state = "on"
	}
	inertia.Flash(r, "toast", map[string]string{"title": fmt.Sprintf("%s buttons turned %s", labels[form.Key], state), "color": "success"})

	return web.Back()
}
