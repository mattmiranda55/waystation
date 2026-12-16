// Package clicks counts a click on a broadcast link and sends the reader on to it.
package clicks

import (
	"net/http"
	"strconv"

	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	recipient, err := actions.RecipientByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	position, err := strconv.Atoi(r.PathValue("link"))
	if err != nil {
		return web.Text("Link not found").WithStatus(http.StatusNotFound)
	}

	target, ok, err := actions.RecordClick(r, &recipient, position)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Text("Link not found").WithStatus(http.StatusNotFound)
	}

	return web.Redirect(target)
}
