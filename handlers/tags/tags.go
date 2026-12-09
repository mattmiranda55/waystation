// Package tags renames, merges and deletes tags.
package tags

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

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
		WhereRaw("lower(name) = ?", strings.ToLower(name)).
		WhereNe("id", tag.ID).
		First(r)
	if db.IsNotFound(err) {
		if err := model.Update(r, &tag, db.Values{"name": name}); err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "toast", map[string]string{"title": "Renamed to " + name, "color": "success"})

		return web.Back()
	}
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		_, err := db.Exec(tx, `insert into contact_tag (contact_id, tag_id)
			select contact_id, ? from contact_tag where tag_id = ?
			on conflict do nothing`, target.ID, tag.ID)
		if err != nil {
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
