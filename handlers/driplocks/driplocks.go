// Package driplocks locks a drip campaign so nothing in it can change, and unlocks it.
package driplocks

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setLocked(r, true, "locked")
}

func Destroy(r *web.Request) *web.Response {
	return setLocked(r, false, "unlocked")
}

func setLocked(r *web.Request, locked bool, verb string) *web.Response {
	drip, err := model.FromRoute[models.DripCampaign](r, "drip_campaign")
	if err != nil {
		return web.Fail(err)
	}
	if drip.Status == models.DripArchived {
		return web.Invalid("lock", "This drip campaign is archived, so it can't be changed.")
	}
	if err := model.Update(r, &drip, db.Values{"locked": locked, "updated_by_id": models.CurrentUser(r).ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": drip.Name + " " + verb, "color": "neutral"})

	return web.Back()
}
