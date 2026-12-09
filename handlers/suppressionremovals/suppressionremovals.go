// Package suppressionremovals takes several addresses off the suppression list at once.
package suppressionremovals

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Removal struct {
	Suppressions []int64 `json:"suppressions"`
	Note         string  `json:"note"`
}

func (f *Removal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Suppressions, rule.Required, rule.Max(1000)),
		rule.Field(&f.Note, rule.Message(rule.Required, "Add a note so others know why these were removed."), rule.Max(1000)),
	)
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if err := models.RemoveSuppressions(r, user); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Removal]()
	if err != nil {
		return web.Fail(err)
	}

	suppressions, err := model.Query[models.Suppression]().WhereIn("id", form.Suppressions).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		for _, suppression := range suppressions {
			if err := actions.Unsuppress(tx, &suppression, user, form.Note); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("Removed %d addresses from the suppression list", len(suppressions))
	if len(suppressions) == 1 {
		title = "Removed 1 address from the suppression list"
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
