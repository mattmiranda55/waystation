// Package mailboxreminders emails a rep who hasn't connected a mailbox yet.
package mailboxreminders

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.Status != models.Active {
		return web.Abortf(http.StatusConflict, "Only active users can connect a mailbox.")
	}
	connected, err := model.Query[models.Mailbox]().WhereEq("user_id", user.ID).WhereEq("status", models.MailboxConnected).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if connected {
		return web.Abortf(http.StatusConflict, "%s already has a connected mailbox.", user.Name)
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	err = mail.To(user.MailAddress()).Queue(r, mails.MailboxReminder{
		Organization: settings.OrganizationName,
		SentBy:       models.CurrentUser(r).Name,
		URL:          urls.To(r, "/account"),
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Reminder sent to " + user.Name, "color": "success"})

	return web.Back()
}
