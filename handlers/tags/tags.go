// Package tags renames, merges and deletes tags.
package tags

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Rename struct {
	Name string `json:"name"`
}

func (f *Rename) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
	)
}

// Update renames the tag. Renaming it to another tag's name merges the two.
func Update(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Rename]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)

	target, err := model.Query[models.Tag]().
		WhereEq("normalized_name", strings.ToLower(name)).
		WhereNe("id", tag.ID).
		First(r)
	if db.IsNotFound(err) {
		old := tag.Name
		err := db.Transaction(r, func(tx context.Context) error {
			if err := model.Update(tx, &tag, db.Values{"name": name}); err != nil {
				return err
			}
			return actions.RenameTagInRules(tx, old, name)
		})
		if err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", map[string]string{"title": "Renamed to " + name, "color": "success"})

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		alreadyTagged := db.Table("contact_tag").Select("contact_id").WhereEq("tag_id", target.ID)
		contactIDs, err := db.Table("contact_tag").WhereEq("tag_id", tag.ID).WhereNotIn("contact_id", alreadyTagged).Pluck[int64](tx, "contact_id")
		if err != nil {
			return err
		}
		for chunk := range slices.Chunk(contactIDs, 500) {
			rows := make([]db.Values, len(chunk))
			for i, contactID := range chunk {
				rows[i] = db.Values{"contact_id": contactID, "tag_id": target.ID}
			}
			if err := db.Table("contact_tag").Insert(tx, rows...); err != nil {
				return err
			}
		}

		if err := actions.RenameTagInRules(tx, tag.Name, target.Name); err != nil {
			return err
		}

		return model.Delete(tx, &tag)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": tag.Name + " merged into " + target.Name, "color": "success"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.Tag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &tag); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": tag.Name + " deleted", "color": "success"})

	return web.Back()
}
