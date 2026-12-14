// Package campaignschedules schedules a draft campaign, or sends it now.
package campaignschedules

import (
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Schedule struct {
	SendAt *time.Time `json:"send_at"`
}

func Store(r *web.Request) *web.Response {
	campaign, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}
	if campaign.Status != models.CampaignDraft {
		return web.Invalid("send_at", "This campaign has already been scheduled or sent.")
	}

	var form Schedule
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	sendAt := now
	if form.SendAt != nil {
		if form.SendAt.Before(now) {
			return web.Invalid("send_at", "Pick a time in the future.")
		}
		sendAt = *form.SendAt
	}

	problems, err := actions.CampaignProblems(r, &campaign)
	if err != nil {
		return web.Fail(err)
	}
	if len(problems) > 0 {
		return web.Invalid("send_at", problems[0])
	}

	user := models.CurrentUser(r)
	err = actions.UpdateCampaignDraft(r, &campaign, "send_at", db.Values{
		"status":       string(models.CampaignScheduled),
		"scheduled_at": sendAt,
		"sent_by_id":   user.ID,
	})
	if err != nil {
		return web.Fail(err)
	}

	if form.SendAt == nil {
		campaign, err = model.Find[models.Campaign](r, campaign.ID)
		if err != nil {
			return web.Fail(err)
		}
		if err := actions.StartCampaign(r, &campaign); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", map[string]string{"title": "Campaign is sending", "color": "success"})
	} else {
		inertia.Flash(r, "toast", map[string]string{"title": "Campaign scheduled", "color": "success"})
	}

	return web.Redirect(fmt.Sprintf("/campaigns/%d", campaign.ID))
}

// Destroy cancels a scheduled send and returns the campaign to drafts. A send that has started can't be cancelled.
func Destroy(r *web.Request) *web.Response {
	campaign, err := model.FromRoute[models.Campaign](r, "campaign")
	if err != nil {
		return web.Fail(err)
	}

	cancelled, err := db.Table("campaigns").
		WhereEq("id", campaign.ID).
		WhereEq("status", string(models.CampaignScheduled)).
		Update(r, db.Values{"status": string(models.CampaignDraft), "scheduled_at": nil, "sent_by_id": nil, "updated_at": date.Now(r), "sort_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if cancelled == 0 {
		inertia.Flash(r, "toast", map[string]string{"title": "This campaign has already started sending.", "color": "error"})
		return web.Redirect(fmt.Sprintf("/campaigns/%d", campaign.ID))
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Send cancelled", "description": "The campaign is a draft again.", "color": "success"})

	return web.Redirect(fmt.Sprintf("/campaigns/%d/edit", campaign.ID))
}
