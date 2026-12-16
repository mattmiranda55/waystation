// Package drippauses pauses a running drip campaign and resumes it.
package drippauses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status != models.DripRunning {
		return web.Invalid("pause", "Only a running drip campaign can be paused.")
	}
	if err := actions.PauseDrip(r, &drip); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": drip.Name + " paused", "color": "neutral"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status != models.DripPaused {
		return web.Invalid("pause", "Only a paused drip campaign can be resumed.")
	}
	emails, err := actions.DripEmails(r, drip.ID)
	if err != nil {
		return web.Fail(err)
	}
	problems, err := actions.DripProblems(r, &drip, emails)
	if err != nil {
		return web.Fail(err)
	}
	if len(problems) > 0 {
		return web.Invalid("pause", problems[0])
	}
	if err := actions.ResumeDrip(r, &drip); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": drip.Name + " resumed", "color": "success"})

	return web.Back()
}
