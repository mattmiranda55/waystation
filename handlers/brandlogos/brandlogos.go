// Package brandlogos serves the brand logos to the app, public pages and emails.
package brandlogos

import (
	"net/http"

	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	var stored *string
	if settings != nil {
		switch r.PathValue("logo") {
		case "logo":
			stored = settings.BrandLogo
		case "logo-dark":
			stored = settings.BrandLogoDark
		}
	}
	if stored == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.From(r), *stored).
		WithHeader("Content-Type", "image/png").
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "public, max-age=31536000, immutable")
}
