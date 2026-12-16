// Package opens serves the tracking pixel in broadcast emails.
package opens

import (
	"go.laravel.com/web"

	"app/actions"
)

// pixel is a transparent 1x1 GIF.
const pixel = "GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\x00\x00\x00!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;"

func Show(r *web.Request) *web.Response {
	recipient, err := actions.RecipientByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordOpen(r, &recipient, r.UserAgent()); err != nil {
		return web.Fail(err)
	}

	return web.Text(pixel).WithHeader("Content-Type", "image/gif").WithHeader("Cache-Control", "no-store")
}
