// Package preferencesuppressions lets a contact unsubscribe from all email, or subscribe again, from the preference center.
package preferencesuppressions

import (
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	recipient, err := actions.RecipientByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UnsubscribeFromAll(r, &recipient); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	recipient, err := actions.RecipientByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Resubscribe(r, recipient.Email); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
