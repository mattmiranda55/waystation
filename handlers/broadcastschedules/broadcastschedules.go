// Package broadcastschedules schedules a draft broadcast, or sends it now.
package broadcastschedules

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
	broadcast, err := model.FromRoute[models.Broadcast](r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}
	if broadcast.Status != models.BroadcastDraft {
		return web.Invalid("send_at", "This broadcast has already been scheduled or sent.")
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

	problems, err := actions.BroadcastProblems(r, &broadcast)
	if err != nil {
		return web.Fail(err)
	}
	if len(problems) > 0 {
		return web.Invalid("send_at", problems[0])
	}

	user := models.CurrentUser(r)
	err = actions.UpdateBroadcastDraft(r, &broadcast, "send_at", db.Values{
		"status":       string(models.BroadcastScheduled),
		"scheduled_at": sendAt,
		"sent_by_id":   user.ID,
	})
	if err != nil {
		return web.Fail(err)
	}

	if form.SendAt == nil {
		broadcast, err = model.Find[models.Broadcast](r, broadcast.ID)
		if err != nil {
			return web.Fail(err)
		}
		if err := actions.StartBroadcast(r, &broadcast); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", map[string]string{"title": "Broadcast is sending", "color": "success"})
	} else {
		inertia.Flash(r, "toast", map[string]string{"title": "Broadcast scheduled", "color": "success"})
	}

	return web.Redirect(fmt.Sprintf("/broadcasts/%d", broadcast.ID))
}

// Destroy cancels a scheduled send and returns the broadcast to drafts. A send that has started can't be cancelled.
func Destroy(r *web.Request) *web.Response {
	broadcast, err := model.FromRoute[models.Broadcast](r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}

	cancelled, err := db.Table("broadcasts").
		WhereEq("id", broadcast.ID).
		WhereEq("status", string(models.BroadcastScheduled)).
		Update(r, db.Values{"status": string(models.BroadcastDraft), "scheduled_at": nil, "sent_by_id": nil, "updated_at": date.Now(r), "sort_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if cancelled == 0 {
		inertia.Flash(r, "toast", map[string]string{"title": "This broadcast has already started sending.", "color": "error"})
		return web.Redirect(fmt.Sprintf("/broadcasts/%d", broadcast.ID))
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Send cancelled", "description": "The broadcast is a draft again.", "color": "success"})

	return web.Redirect(fmt.Sprintf("/broadcasts/%d/edit", broadcast.ID))
}
