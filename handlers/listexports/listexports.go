// Package listexports downloads a static list's members as CSV.
package listexports

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/lists"
	"app/models"
	"app/support/exports"
	"app/support/props"
)

func Show(r *web.Request) *web.Response {
	list, err := model.Query[models.List]().WhereEq("kind", models.StaticList).FromRoute(r, "list")
	if err != nil {
		return web.Fail(err)
	}

	var filters lists.ShowFilters
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}

	available, err := props.ExportColumns(r, models.ContactField, lists.ExportColumns)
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

	query := lists.Members(list.ID, filters.Search).With("company", "owner", "tags")
	if len(selection.IDs) > 0 {
		query = query.WhereIn("id", selection.IDs)
	}

	return exports.Download(r, exports.Slug(list.Name), columns, query.ChunkByID(r, 500), func(chunk []models.Contact) ([][]string, error) {
		type joined struct {
			ContactID int64
			JoinedAt  time.Time
		}
		rows, err := db.Table("list_members").
			Select("contact_id", "joined_at").
			WhereEq("list_id", list.ID).
			WhereIn("contact_id", model.Keys(chunk)).
			Get[joined](r)
		if err != nil {
			return nil, err
		}
		joinedAt := map[int64]time.Time{}
		for _, row := range rows {
			joinedAt[row.ContactID] = row.JoinedAt
		}

		lines := make([][]string, len(chunk))
		for i, contact := range chunk {
			for _, column := range columns {
				value := exports.ContactCell(&contact, column.Key, loc)
				if column.Key == "joined_at" {
					at := joinedAt[contact.ID]
					value = exports.Time(&at, loc)
				}
				lines[i] = append(lines[i], value)
			}
		}
		return lines, nil
	})
}
