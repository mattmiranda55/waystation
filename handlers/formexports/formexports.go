// Package formexports downloads a form's submissions as CSV.
package formexports

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/forms"
	"app/models"
	"app/support/exports"
)

func Show(r *web.Request) *web.Response {
	form, err := forms.Query().FromRoute(r, "form")
	if err != nil {
		return web.Fail(err)
	}
	filters := forms.DefaultFilters()
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}
	available, err := forms.ExportColumns(r, &form)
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

	query := forms.Submissions(form.ID, filters).With("contact")
	if len(selection.IDs) > 0 {
		query = forms.Submissions(form.ID, forms.DefaultFilters()).WhereIn("id", selection.IDs).With("contact")
	}

	return exports.Download(r, exports.Slug(form.Name)+"-submissions", columns, query.ChunkByID(r, 500), func(chunk []models.InboundLead) ([][]string, error) {
		lines := make([][]string, len(chunk))
		for i, lead := range chunk {
			for _, column := range columns {
				lines[i] = append(lines[i], cell(&lead, column.Key, loc))
			}
		}
		return lines, nil
	})
}

func cell(lead *models.InboundLead, key string, loc *time.Location) string {
	switch key {
	case "email":
		return lead.Contact.Email
	case "name":
		return exports.Text(lead.Contact.Name)
	case "outcome":
		if lead.Existing {
			return "Updated"
		}
		return "New"
	case "page_url":
		return exports.Text(lead.PageURL)
	case "referrer":
		return exports.Text(lead.Referrer)
	case "ip_address":
		return exports.Text(lead.IPAddress)
	case "submitted_at":
		return exports.Time(&lead.ReceivedAt, loc)
	}

	for _, field := range lead.Fields.V {
		if field.Key == key {
			return field.Value
		}
	}

	return ""
}
