// Package broadcastduplicates copies a broadcast into a new draft.
package broadcastduplicates

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	broadcast, err := model.FromRoute[models.Broadcast](r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	copied := models.Broadcast{
		Name:               broadcast.Name + " (copy)",
		Status:             models.BroadcastDraft,
		FromName:           broadcast.FromName,
		FromLocal:          broadcast.FromLocal,
		FromDomain:         broadcast.FromDomain,
		ReplyTo:            broadcast.ReplyTo,
		Subject:            broadcast.Subject,
		Preheader:          broadcast.Preheader,
		ListID:             broadcast.ListID,
		SubscriptionTypeID: broadcast.SubscriptionTypeID,
		TemplateID:         broadcast.TemplateID,
		TrackOpens:         broadcast.TrackOpens,
		TrackClicks:        broadcast.TrackClicks,
		UpdatedByID:        &user.ID,
	}
	if err := model.Create(r, &copied); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"title":       "Broadcast duplicated",
		"description": fmt.Sprintf("%q is saved as a draft.", copied.Name),
		"color":       "success",
	})

	return web.Redirect(fmt.Sprintf("/broadcasts/%d/edit", copied.ID))
}
