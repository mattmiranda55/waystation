// Package contactexports downloads the contacts list as CSV.
package contactexports

import (
	"go.laravel.com/web"

	"app/handlers/contacts"
	"app/models"
	"app/support/exports"
	"app/support/props"
)

func Show(r *web.Request) *web.Response {
	var filters contacts.Filters
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}

	available, err := props.ExportColumns(r, models.ContactField, contacts.ExportColumns)
	if err != nil {
		return web.Fail(err)
	}
	columns, err := exports.Columns(available, selection.Columns)
	if err != nil {
		return web.Fail(err)
	}
	loc, err := exports.Location(r)
	if err != nil {
		return web.Fail(err)
	}

	query := contacts.Filtered(filters).With("company", "owner", "tags")
	if len(selection.IDs) > 0 {
		query = query.WhereIn("id", selection.IDs)
	}

	return exports.Download(r, "contacts", columns, query.ChunkByID(r, 500), func(chunk []models.Contact) ([][]string, error) {
		lines := make([][]string, len(chunk))
		for i, contact := range chunk {
			for _, column := range columns {
				lines[i] = append(lines[i], exports.ContactCell(&contact, column.Key, loc))
			}
		}
		return lines, nil
	})
}
