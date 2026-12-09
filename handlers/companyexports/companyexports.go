// Package companyexports downloads the companies list as CSV.
package companyexports

import (
	"strconv"
	"time"

	"go.laravel.com/web"

	"app/handlers/companies"
	"app/models"
	"app/support/exports"
	"app/support/props"
)

func Show(r *web.Request) *web.Response {
	var filters companies.Filters
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}

	available, err := props.ExportColumns(r, models.CompanyField, companies.ExportColumns)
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

	query := companies.Filtered(filters)
	if len(selection.IDs) > 0 {
		query = query.WhereIn("id", selection.IDs)
	}

	return exports.Download(r, "companies", columns, query.ChunkByID(r, 500), func(chunk []models.Company) ([][]string, error) {
		lines := make([][]string, len(chunk))
		for i, company := range chunk {
			for _, column := range columns {
				lines[i] = append(lines[i], cell(&company, column.Key, loc))
			}
		}
		return lines, nil
	})
}

func cell(company *models.Company, key string, loc *time.Location) string {
	switch key {
	case "name":
		return company.Name
	case "domain":
		return exports.Text(company.Domain)
	case "owner":
		if company.Owner == nil {
			return ""
		}
		return company.Owner.Name
	case "contacts_count":
		return strconv.Itoa(*company.ContactsCount)
	case "created_at":
		return exports.Time(&company.CreatedAt, loc)
	case "last_activity_at":
		return exports.Time(company.LastActivityAt, loc)
	}

	return exports.Custom(company.CustomFields.V[key])
}
