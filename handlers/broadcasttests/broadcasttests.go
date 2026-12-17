// Package broadcasttests sends a draft broadcast to a few addresses with sample data.
package broadcasttests

import (
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type TestSend struct {
	Recipients []string `json:"recipients"`
}

func (f *TestSend) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recipients,
			rule.Message(rule.Required, "Add at least one address."),
			rule.Max(10).Message("Send a test to 10 addresses at most."),
			rule.Each(rule.Email.Message("Check the address at position :position.")),
		),
	)
}

func Store(r *web.Request) *web.Response {
	broadcast, err := model.Query[models.Broadcast]().With("template").FromRoute(r, "broadcast")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TestSend]()
	if err != nil {
		return web.Fail(err)
	}
	if broadcast.Status != models.BroadcastDraft {
		return web.Invalid("recipients", "Only draft broadcasts can send a test.")
	}
	if broadcast.Template == nil {
		return web.Invalid("recipients", "Choose a template before sending a test.")
	}
	if broadcast.FromDomain == "" {
		return web.Invalid("recipients", "Choose a sending domain before sending a test.")
	}

	fields, err := actions.MergeFields(r)
	if err != nil {
		return web.Fail(err)
	}
	values := actions.SampleValues(fields, broadcast.Subject)

	message := mail.Message{
		From:    mail.Addr(broadcast.FromAddress(), broadcast.FromName),
		Subject: "[Test] " + actions.Merge(broadcast.Subject, values, false),
		HTML:    actions.Merge(actions.WithPreheader(actions.Sections(broadcast.Template.HTML, false), broadcast.Preheader), values, true),
		Text:    actions.Merge(actions.Sections(broadcast.Template.Text, false), values, false),
	}
	if broadcast.ReplyTo != nil {
		message.ReplyTo = []mail.Address{mail.Addr(*broadcast.ReplyTo)}
	}
	for _, recipient := range form.Recipients {
		if err := mail.To(mail.Addr(recipient)).Queue(r, message); err != nil {
			return web.Fail(err)
		}
	}

	user := models.CurrentUser(r)
	if err := model.Update(r, user, db.Values{"test_recipients": db.NewJSON(form.Recipients)}); err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateBroadcastDraft(r, &broadcast, "recipients", db.Values{
		"last_test_sent_at": date.Now(r),
		"html":              broadcast.Template.HTML,
		"text":              broadcast.Template.Text,
	}); err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("Test sent to %d addresses", len(form.Recipients))
	if len(form.Recipients) == 1 {
		title = "Test sent to " + form.Recipients[0]
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
