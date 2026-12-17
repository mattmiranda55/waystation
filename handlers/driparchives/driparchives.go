// Package driparchives archives a drip campaign that has started.
package driparchives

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

type Archive struct {
	InProgress string `json:"in_progress"`
}

func (f *Archive) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.InProgress,
		rule.Required.Message("Choose what happens to contacts in progress."),
		rule.In("finish", "end"),
	))
}

func Store(r *web.Request) *web.Response {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status != models.DripRunning && drip.Status != models.DripPaused {
		return web.Invalid("in_progress", "Only a running or paused drip campaign can be archived.")
	}
	form, err := r.Validate[Archive]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ArchiveDrip(r, &drip, form.InProgress == "finish"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": drip.Name + " archived", "color": "neutral"})

	return web.Redirect(fmt.Sprintf("/drip-campaigns/%d", drip.ID))
}
