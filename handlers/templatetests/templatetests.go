// Package templatetests sends the template being edited to a few addresses, filled with sample data.
package templatetests

import (
	"fmt"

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
	Subject    *string  `json:"subject"`
	HTML       *string  `json:"html"`
	Text       *string  `json:"text"`
}

func (f *TestSend) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Recipients,
			rule.Message(rule.Required, "Add at least one address."),
			rule.Max(10).Message("Send a test to 10 addresses at most."),
			rule.Each(rule.Email.Message("Check the address at position :position.")),
		),
		rule.Field(&f.Subject, rule.Max(255)),
		rule.Field(&f.HTML, rule.Max(1_000_000)),
		rule.Field(&f.Text, rule.Max(1_000_000)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TestSend]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.SendyTags(r, form.Subject, form.HTML, form.Text); err != nil {
		return web.Fail(err)
	}
	fields, err := actions.MergeFields(r)
	if err != nil {
		return web.Fail(err)
	}
	values := actions.SampleValues(fields, deref(form.Subject))

	message := mail.Message{
		Subject: "[Test] " + actions.Merge(deref(form.Subject), values, false),
		HTML:    actions.Merge(actions.Sections(deref(form.HTML), false), values, true),
		Text:    actions.Merge(actions.Sections(deref(form.Text), false), values, false),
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

	title := fmt.Sprintf("Test sent to %d addresses", len(form.Recipients))
	if len(form.Recipients) == 1 {
		title = "Test sent to " + form.Recipients[0]
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
