// Package leads is the lead inbox, where new inbound leads are qualified or rejected.
package leads

import (
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/props"
	"app/support/tables"
)

type Filters struct {
	Status  models.LeadStatus `json:"status"`
	Search  string            `json:"search"`
	Sources []string          `json:"sources"`
	Owners  []int64           `json:"owners"`
	Sort    string            `json:"sort"`
	PerPage int               `json:"per_page"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.LeadStatuses...)),
		rule.Field(&f.Sort, rule.In("received_at", "-received_at")),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

func DefaultFilters() Filters {
	return Filters{Status: models.NewLead, Sort: "-received_at", PerPage: 25}
}

var ExportColumns = []props.ExportColumn{
	{Key: "email", Label: "Email"},
	{Key: "name", Label: "Name"},
	{Key: "company", Label: "Company"},
	{Key: "source", Label: "Source"},
	{Key: "owner", Label: "Owner"},
	{Key: "routing_rule", Label: "Routing rule"},
	{Key: "status", Label: "Status"},
	{Key: "rejection_reason", Label: "Rejection reason"},
	{Key: "received_at", Label: "Received"},
	{Key: "fields", Label: "Submitted fields", Default: new(false)},
}

// Filtered is the leads the search, source and owner filters match, in every status.
func Filtered(filters Filters) *model.Builder[models.InboundLead] {
	query := model.Query[models.InboundLead]()
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search) + "%"
		companies := db.Table("companies").Select("id").WhereLike("name", pattern, false)
		query = query.WhereIn("contact_id", db.Table("contacts").Select("id").WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false).OrWhereGroup(func(q *db.Query) *db.Query {
				return q.WhereIn("company_id", companies)
			})
		}))
	}
	if len(filters.Sources) > 0 {
		ids := []int64{}
		for _, value := range filters.Sources {
			_, id, _ := strings.Cut(value, ":")
			if parsed, err := strconv.ParseInt(id, 10, 64); err == nil {
				ids = append(ids, parsed)
			}
		}
		query = query.WhereIn("lead_source_id", ids)
	}
	if len(filters.Owners) > 0 {
		query = query.WhereIn("contact_id", db.Table("contacts").Select("id").WhereIn("owner_id", filters.Owners))
	}

	return query
}

// Sorted puts the leads in the order the filters ask for, newest first by default.
func Sorted(query *model.Builder[models.InboundLead], sort string) *model.Builder[models.InboundLead] {
	if sort == "received_at" {
		return query.OrderBy("received_at").OrderBy("id")
	}

	return query.OrderByDesc("received_at").OrderByDesc("id")
}

func Index(r *web.Request) *web.Response {
	filters := DefaultFilters()
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	counts := map[models.LeadStatus]int{}
	for _, status := range models.LeadStatuses {
		total, err := Filtered(filters).WhereEq("status", status).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[status] = total
	}

	page, err := Sorted(Filtered(filters).WhereEq("status", filters.Status), filters.Sort).
		With("contact.company", "contact.owner", "lead_source").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}
	editable, err := models.EditableBy(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	sources, err := model.Query[models.LeadSource]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	sourceOptions := make([]map[string]any, len(sources))
	for i, source := range sources {
		sourceOptions[i] = map[string]any{"value": source.Value(), "label": source.Name, "kind": source.Kind}
	}

	users, err := model.Query[models.User]().WhereEq("status", models.Active).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	owners := make([]map[string]any, len(users))
	for i, user := range users {
		owners[i] = map[string]any{"id": user.ID, "name": user.Name, "team": user.Team}
	}

	return inertia.Render("Leads/Index", inertia.Props{
		"filters":       filters,
		"counts":        counts,
		"sources":       sourceOptions,
		"owners":        owners,
		"rejectReasons": models.RejectReasons,
		"exportColumns": ExportColumns,
		"leads": tables.From(page, func(lead models.InboundLead) map[string]any {
			return Row(&lead, editable)
		}),
	})
}

// Row is how the inbox shows one lead.
func Row(lead *models.InboundLead, editable models.Editable) map[string]any {
	contact := lead.Contact
	name := contact.Email
	if contact.Name != nil {
		name = *contact.Name
	}
	var company, owner any
	if contact.Company != nil {
		company = props.Ref{ID: contact.Company.ID, Name: contact.Company.Name}
	}
	if contact.Owner != nil {
		owner = props.Ref{ID: contact.Owner.ID, Name: contact.Owner.Name}
	}

	routing := map[string]any{"kind": lead.Routing}
	switch lead.Routing {
	case models.RoutedByRule:
		routing["rule"] = map[string]any{"id": lead.RoutingRuleID, "name": lead.RoutingLabel}
	case models.Reassigned:
		routing["by"] = lead.RoutingLabel
	}

	var rejection any
	if lead.Status == models.RejectedLead && lead.RejectionReason != nil {
		rejection = map[string]any{"reason": *lead.RejectionReason, "note": lead.RejectionNote}
	}

	return map[string]any{
		"id": lead.ID,
		"contact": map[string]any{
			"id": contact.ID, "name": name, "email": contact.Email, "company": company, "existing": lead.Existing,
		},
		"source": map[string]any{
			"value": lead.LeadSource.Value(), "id": lead.LeadSource.ID, "name": lead.LeadSource.Name, "kind": lead.LeadSource.Kind,
		},
		"owner":       owner,
		"routing":     routing,
		"fields":      lead.Fields.V,
		"received_at": lead.ReceivedAt,
		"rejection":   rejection,
		"editable":    editable.Allows(contact.OwnerID),
	}
}
