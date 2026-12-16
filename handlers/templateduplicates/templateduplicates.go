// Package templateduplicates copies a template, for changing one that broadcasts already use.
package templateduplicates

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	template, err := model.FromRoute[models.Template](r, "template")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	copied := models.Template{
		Name:        "Copy of " + template.Name,
		Subject:     template.Subject,
		HTML:        template.HTML,
		Text:        template.Text,
		UpdatedByID: &user.ID,
	}
	if err := model.Create(r, &copied); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Created " + copied.Name, "color": "success"})

	return web.Redirect(fmt.Sprintf("/templates/%d/edit", copied.ID))
}
