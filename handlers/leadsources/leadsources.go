// Package leadsources adds, renames and deletes the API sources that send leads.
package leadsources

import (
	"crypto/rand"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SourceForm struct {
	Name string `json:"name"`
}

func (f *SourceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Name the system that posts leads."), rule.Max(255)),
	)
}

// Store adds an API source and flashes its key once. Only the key's hash is kept.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SourceForm]()
	if err != nil {
		return web.Fail(err)
	}

	key := NewKey()
	source := models.LeadSource{
		Name:        strings.TrimSpace(form.Name),
		Kind:        models.APISource,
		KeyHash:     new(models.HashToken(key)),
		KeyHint:     new(key[:8]),
		CreatedByID: &models.CurrentUser(r).ID,
	}
	if err := model.Create(r, &source); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "leadKey", map[string]string{"source": source.Name, "key": key})

	return web.Back()
}

func NewKey() string {
	return models.LeadKeyPrefix + rand.Text() + rand.Text()[:6]
}

func Update(r *web.Request) *web.Response {
	source, err := model.Query[models.LeadSource]().WhereEq("kind", models.APISource).WhereNull("deleted_at").FromRoute(r, "source")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SourceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &source, db.Values{"name": strings.TrimSpace(form.Name)}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Source renamed", "color": "success"})

	return web.Back()
}

// Destroy stops the source's key from working. Leads it already sent stay in the inbox.
func Destroy(r *web.Request) *web.Response {
	source, err := model.Query[models.LeadSource]().WhereEq("kind", models.APISource).WhereNull("deleted_at").FromRoute(r, "source")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &source, db.Values{"deleted_at": date.Now(r), "key_hash": nil}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": source.Name + " deleted", "color": "neutral"})

	return web.Back()
}
