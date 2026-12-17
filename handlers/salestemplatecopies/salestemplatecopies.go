// Package salestemplatecopies gives a rep a private copy of a sales template to edit.
package salestemplatecopies

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/salestemplates"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	template, err := salestemplates.Find(r)
	if err != nil {
		return web.Fail(err)
	}
	copied, err := actions.CopySalesTemplate(r, &template, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Created " + copied.Name, "color": "success"})

	return web.Redirect(fmt.Sprintf("/sales-templates/%d/edit", copied.ID))
}
