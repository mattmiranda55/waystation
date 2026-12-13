// Package leadexports downloads the lead inbox as CSV.
package leadexports

import (
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/leads"
	"app/models"
	"app/support/exports"
)

func Show(r *web.Request) *web.Response {
	filters := leads.DefaultFilters()
	var selection exports.Selection
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	if err := r.QueryInto(&selection); err != nil {
		return web.Fail(err)
	}
	columns, err := exports.Columns(leads.ExportColumns, selection.Columns)
	if err != nil {
		return web.Fail(err)
	}
	loc, err := exports.Location(r)
	if err != nil {
		return web.Fail(err)
	}

	query := leads.Filtered(filters).WhereEq("status", filters.Status).With("contact.company", "contact.owner", "lead_source")
	if len(selection.IDs) > 0 {
		query = leads.Filtered(leads.Filters{}).WhereIn("id", selection.IDs).With("contact.company", "contact.owner", "lead_source")
	}

	return exports.Download(r, "leads-"+string(filters.Status), columns, query.ChunkByID(r, 500), func(chunk []models.InboundLead) ([][]string, error) {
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
	case "source":
		return lead.LeadSource.Name
	case "routing_rule":
		if lead.Routing == models.RoutedByRule {
			return exports.Text(lead.RoutingLabel)
		}
		return ""
	case "status":
		return exports.Label(string(lead.Status))
	case "rejection_reason":
		return exports.Text(lead.RejectionReason)
	case "received_at":
		return exports.Time(&lead.ReceivedAt, loc)
	case "fields":
		parts := make([]string, len(lead.Fields.V))
		for i, field := range lead.Fields.V {
			parts[i] = field.Label + ": " + field.Value
		}
		return strings.Join(parts, "; ")
	}

	return exports.ContactCell(lead.Contact, key, loc)
}
