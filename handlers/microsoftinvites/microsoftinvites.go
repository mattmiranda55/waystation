// Package microsoftinvites accepts an invite by signing in with Microsoft instead of setting a password.
package microsoftinvites

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"app/support/microsoft"
)

func Show(r *web.Request) *web.Response {
	microsoft.SetIntent(r, microsoft.Invite+r.PathValue("token"))

	return social.Redirect(r, social.Microsoft)
}
