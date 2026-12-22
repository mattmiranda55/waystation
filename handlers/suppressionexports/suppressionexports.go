// Package suppressionexports downloads the suppression list as CSV.
package suppressionexports

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/suppressions"
	"app/models"
	"app/support/exports"
)

func Show(r *web.Request) *web.Response {
	var filters suppressions.Filters
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}
	columns, err := exports.Columns(suppressions.ExportColumns, selection.Columns)
	if err != nil {
		return web.Fail(err)
	}
	loc, err := exports.Location(r)
	if err != nil {
		return web.Fail(err)
	}

	query, err := suppressions.Filtered(r, filters)
	if err != nil {
		return web.Fail(err)
	}
	if len(selection.IDs) > 0 {
		query = query.WhereIn("id", selection.IDs)
	}

	return exports.Download(r, "suppressions", columns, query.With("broadcast", "drip_campaign", "sequence").ChunkByID(r, 500), func(chunk []models.Suppression) ([][]string, error) {
		lines := make([][]string, len(chunk))
		for i, suppression := range chunk {
			for _, column := range columns {
				lines[i] = append(lines[i], cell(&suppression, column.Key, loc))
			}
		}
		return lines, nil
	})
}

func cell(suppression *models.Suppression, key string, loc *time.Location) string {
	switch key {
	case "email":
		return suppression.Email
	case "reason":
		return exports.Label(string(suppression.Reason))
	case "source":
		return suppression.SourceName
	case "suppressed_at":
		return exports.Time(&suppression.SuppressedAt, loc)
	case "trigger":
		return suppressions.Trigger(suppression)
	case "detail":
		return exports.Text(suppression.Detail)
	}

	return ""
}
