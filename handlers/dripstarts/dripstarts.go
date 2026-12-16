// Package dripstarts starts a drip campaign, which enrolls everyone on its list.
package dripstarts

import (
	"fmt"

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
	if drip.Status != models.DripDraft {
		return web.Invalid("start", "This drip campaign has already started.")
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
		return web.Invalid("start", problems[0])
	}

	if err := actions.StartDrip(r, &drip); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": drip.Name + " started", "color": "success"})

	return web.Redirect(fmt.Sprintf("/drip-campaigns/%d", drip.ID))
}
