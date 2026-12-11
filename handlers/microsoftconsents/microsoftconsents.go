// Package microsoftconsents sends an admin to Microsoft to approve Waystation's mail permissions for the whole tenant.
package microsoftconsents

import (
	"net/url"

	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"app/support/microsoft"
)

func Store(r *web.Request) *web.Response {
	microsoft.SetIntent(r, microsoft.Consent)

	return social.RedirectWith(r, social.Microsoft, social.Options{
		Scopes: microsoft.MailScopes,
		Params: url.Values{"prompt": {"admin_consent"}},
	})
}
