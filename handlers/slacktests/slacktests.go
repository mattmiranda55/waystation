// Package slacktests posts a sample of an event to a Slack channel, built from the latest record of that kind.
package slacktests

import (
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/slack"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type TestForm struct {
	Event   string `json:"event"`
	Channel string `json:"channel"`
}

func (f *TestForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Event, rule.Message(rule.Required, "Pick an event."), rule.In(models.SlackEventValues()...)),
		rule.Field(&f.Channel, rule.Message(rule.Required, "Pick a channel.")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TestForm]()
	if err != nil {
		return web.Fail(err)
	}
	label := models.SlackEventLabel(form.Event)

	id, text, err := latest(r, form.Event)
	if db.IsNotFound(err) {
		return toast(r, fmt.Sprintf("Nothing to test with yet. A test uses the latest %s.", strings.ToLower(label)), "warning")
	}
	if err != nil {
		return web.Fail(err)
	}
	message, err := actions.SlackEventMessage(r, form.Event, id, text, "Test post from Waystation settings")
	if err != nil {
		return web.Fail(err)
	}

	err = actions.PostToSlack(r, &models.SlackRule{ChannelID: form.Channel}, message)
	var refused *slack.RejectedError
	if errors.As(err, &refused) {
		return toast(r, "Slack refused the test post: "+refused.Code, "error")
	}
	if err != nil {
		return web.Fail(err)
	}

	return toast(r, "Test post sent", "success")
}

func toast(r *web.Request, title, color string) *web.Response {
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": color})

	return web.Back()
}

// latest is the newest record the event is about, with the reply's preview for replies.
func latest(r *web.Request, event string) (int64, string, error) {
	switch event {
	case models.SlackLeadCreated:
		id, err := db.Table("leads").OrderByDesc("id").Value[int64](r, "id")
		return id, "", err
	case models.SlackLeadAssigned:
		id, err := db.Table("leads").
			WhereIn("contact_id", db.Table("contacts").Select("id").WhereNotNull("owner_id")).
			OrderByDesc("id").
			Value[int64](r, "id")
		return id, "", err
	case models.SlackReplyReceived:
		var reply struct {
			EnrollmentID int64  `db:"enrollment_id"`
			Preview      string `db:"preview"`
		}
		err := db.Table("inbound_messages").Select("enrollment_id", "preview").
			WhereNotNull("enrollment_id").
			WhereEq("auto_reply", false).
			WhereNull("bounce").
			OrderByDesc("id").
			FirstInto(r, &reply)
		return reply.EnrollmentID, reply.Preview, err
	case models.SlackBroadcastSent:
		id, err := db.Table("broadcasts").WhereEq("status", models.BroadcastSent).OrderByDesc("id").Value[int64](r, "id")
		return id, "", err
	case models.SlackSuppressionAdded:
		id, err := db.Table("suppressions").OrderByDesc("id").Value[int64](r, "id")
		return id, "", err
	default:
		id, err := db.Table("tasks").WhereNotNull("due_at").OrderByDesc("due_at").Value[int64](r, "id")
		return id, "", err
	}
}
