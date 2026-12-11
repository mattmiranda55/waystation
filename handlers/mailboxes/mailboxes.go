// Package mailboxes connects and disconnects the signed-in user's Microsoft 365 mailbox.
package mailboxes

import (
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/microsoft"
)

func Store(r *web.Request) *web.Response {
	microsoft.SetIntent(r, microsoft.Mailbox)

	return social.RedirectWith(r, social.Microsoft, social.Options{
		Scopes: microsoft.MailScopes,
		Params: url.Values{"prompt": {"select_account"}, "login_hint": {models.CurrentUser(r).Email}},
	})
}

func Destroy(r *web.Request) *web.Response {
	if _, err := model.Query[models.Mailbox]().WhereEq("user_id", models.CurrentUser(r).ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Mailbox disconnected", "color": "neutral"})

	return web.Back()
}
