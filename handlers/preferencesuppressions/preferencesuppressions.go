// Package preferencesuppressions lets a contact unsubscribe from all email, or subscribe again, from the preference center.
package preferencesuppressions

import (
	"go.laravel.com/web"

	"app/actions"
)

func Store(r *web.Request) *web.Response {
	reader, err := actions.ReaderByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UnsubscribeFromAll(r, reader); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	reader, err := actions.ReaderByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.Resubscribe(r, reader.Email); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
