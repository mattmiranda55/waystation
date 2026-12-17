// Package sequenceactivations saves a draft sequence and turns it on, so contacts can be enrolled.
package sequenceactivations

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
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
	if err := auth.Authorize(r, models.UpdateSequence(&sequence)); err != nil {
		return web.Fail(err)
	}
	if sequence.Status != models.SequenceDraft {
		return web.Invalid("name", "This sequence is already active.")
	}

	form, err := r.Validate[actions.SequenceChanges]()
	if err != nil {
		return web.Fail(err)
	}
	problems, err := actions.SequenceProblems(r, form.Name, form.Steps)
	if err != nil {
		return web.Fail(err)
	}
	if len(problems) > 0 {
		return web.InvalidErrors(problems)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		if err := actions.SaveSequence(tx, &sequence, form); err != nil {
			return err
		}

		return model.Update(tx, &sequence, db.Values{"status": string(models.SequenceActive)})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Sequence activated", "description": "You can enroll contacts now.", "color": "success"})

	return web.Redirect(fmt.Sprintf("/sequences/%d", sequence.ID))
}
