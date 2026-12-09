// Package sendyconnections checks a Sendy database before an import starts.
package sendyconnections

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/sendyimports"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[sendyimports.SendyForm]()
	if err != nil {
		return web.Fail(err)
	}
	counts, failed := sendyimports.Check(r, &form)
	if failed != nil {
		return failed
	}

	inertia.Flash(r, "toast", map[string]string{
		"title":       "Connected to " + form.Database,
		"description": fmt.Sprintf("%s lists and %s subscribers to import.", actions.GroupDigits(counts.Lists), actions.GroupDigits(counts.Subscribers)),
		"color":       "success",
	})

	return web.Back()
}
