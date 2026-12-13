// Package leadsourcekeys rotates an API lead source's key.
package leadsourcekeys

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/leadsources"
	"app/models"
)

// Update replaces the key and flashes the new one once. The old key stops working right away.
func Update(r *web.Request) *web.Response {
	source, err := model.Query[models.LeadSource]().WhereEq("kind", models.APISource).WhereNull("deleted_at").FromRoute(r, "source")
	if err != nil {
		return web.Fail(err)
	}

	key := leadsources.NewKey()
	if err := model.Update(r, &source, db.Values{"key_hash": models.HashToken(key), "key_hint": key[:8]}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "leadKey", map[string]string{"source": source.Name, "key": key})

	return web.Back()
}
