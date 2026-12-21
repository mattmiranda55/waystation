// Package branding is the settings page for the install's brand color and logos.
package branding

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	brand, err := actions.CurrentBrand(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Branding", inertia.Props{
		"organization": settings.OrganizationName,
		"brand":        brand,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.BrandForm]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveBrand(r, settings, form); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Branding saved", "color": "success"})

	return web.Back()
}
