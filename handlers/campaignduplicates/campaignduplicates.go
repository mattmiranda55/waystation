// Package campaignduplicates copies a campaign into a new draft.
package campaignduplicates

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	campaign, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	copied := models.Campaign{
		Name:               campaign.Name + " (copy)",
		Status:             models.CampaignDraft,
		FromName:           campaign.FromName,
		FromLocal:          campaign.FromLocal,
		FromDomain:         campaign.FromDomain,
		ReplyTo:            campaign.ReplyTo,
		Subject:            campaign.Subject,
		Preheader:          campaign.Preheader,
		ListID:             campaign.ListID,
		SubscriptionTypeID: campaign.SubscriptionTypeID,
		TemplateID:         campaign.TemplateID,
		TrackOpens:         campaign.TrackOpens,
		TrackClicks:        campaign.TrackClicks,
		UpdatedByID:        &user.ID,
	}
	if err := model.Create(r, &copied); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"title":       "Campaign duplicated",
		"description": fmt.Sprintf("%q is saved as a draft.", copied.Name),
		"color":       "success",
	})

	return web.Redirect(fmt.Sprintf("/campaigns/%d/edit", copied.ID))
}
