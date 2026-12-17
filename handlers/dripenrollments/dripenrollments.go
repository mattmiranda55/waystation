// Package dripenrollments takes a contact out of a drip campaign.
package dripenrollments

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	enrollment, err := model.Query[models.DripEnrollment]().
		With("contact", "drip_campaign").
		WhereEq("drip_campaign_id", r.PathValue("drip_campaign")).
		FromRoute(r, "enrollment")
	if err != nil {
		return web.Fail(err)
	}
	if enrollment.Status != models.DripActive {
		return web.Abortf(http.StatusConflict, "This contact is no longer in the drip campaign.")
	}
	if err := actions.RemoveFromDrip(r, &enrollment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"title": enrollment.Contact.DisplayName() + " removed from " + enrollment.DripCampaign.Name,
		"color": "neutral",
	})

	return web.Back()
}
