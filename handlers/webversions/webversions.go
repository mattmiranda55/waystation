// Package webversions shows a sent broadcast or drip email in the browser.
package webversions

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
)

// The page shows template HTML on the app's own domain, so the sandbox keeps any script in it from running.
const Policy = "sandbox allow-popups allow-popups-to-escape-sandbox allow-top-navigation-by-user-activation; " +
	"default-src 'none'; img-src * data:; style-src * 'unsafe-inline'; font-src * data:"

func Show(r *web.Request) *web.Response {
	body, ok, err := actions.WebVersion(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return web.Text("This email isn't available.").WithStatus(http.StatusNotFound)
	}

	return web.HTML(body).
		WithHeader("Content-Security-Policy", Policy).
		WithHeader("Referrer-Policy", "no-referrer").
		WithHeader("X-Robots-Tag", "noindex")
}
