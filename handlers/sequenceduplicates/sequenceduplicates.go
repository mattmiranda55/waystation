// Package sequenceduplicates copies a sequence and its steps into a new draft.
package sequenceduplicates

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	copied, err := actions.DuplicateSequence(r, &sequence, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"title":       "Sequence duplicated",
		"description": fmt.Sprintf("%q is saved as a draft.", copied.Name),
		"color":       "success",
	})

	return web.Redirect(fmt.Sprintf("/sequences/%d/edit", copied.ID))
}
