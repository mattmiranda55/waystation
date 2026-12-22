// Package leadrouting shows the lead routing rules and API sources, and saves the rule order and fallback owner.
package leadrouting

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().WhereEq("status", models.Active).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	userRows := make([]map[string]any, len(users))
	for i, user := range users {
		userRows[i] = map[string]any{"id": user.ID, "name": user.Name, "team": user.Team}
	}

	teams, err := actions.RoutingTeams(r)
	if err != nil {
		return web.Fail(err)
	}
	fields, err := actions.RoutingFields(r)
	if err != nil {
		return web.Fail(err)
	}

	byRule, err := actions.RecentLeads(r, func(lead models.InboundLead) int64 {
		if lead.Routing == models.RoutedByRule && lead.RoutingRuleID != nil {
			return *lead.RoutingRuleID
		}
		if lead.Routing == models.RoutedFallback {
			return -1
		}
		return 0
	})
	if err != nil {
		return web.Fail(err)
	}
	bySource, err := actions.RecentLeads(r, func(lead models.InboundLead) int64 { return lead.LeadSourceID })
	if err != nil {
		return web.Fail(err)
	}

	rules, err := model.Query[models.RoutingRule]().OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ruleRows := make([]map[string]any, len(rules))
	for i, rule := range rules {
		ruleRows[i] = map[string]any{
			"id":              rule.ID,
			"name":            rule.Name,
			"active":          rule.Active,
			"match":           rule.Match,
			"conditions":      rule.Conditions.V,
			"method":          rule.Method,
			"team_id":         rule.TeamID,
			"include_manager": rule.IncludeManager,
			"user_id":         rule.UserID,
			"leads_30d":       byRule[rule.ID],
			"last_matched_at": rule.LastMatchedAt,
		}
	}

	sources, err := model.Query[models.LeadSource]().With("created_by").
		WhereEq("kind", models.APISource).
		WhereNull("deleted_at").
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	sourceRows := make([]map[string]any, len(sources))
	for i, source := range sources {
		var createdBy any
		if source.CreatedBy != nil {
			createdBy = source.CreatedBy.Name
		}
		sourceRows[i] = map[string]any{
			"id":               source.ID,
			"name":             source.Name,
			"key_hint":         source.KeyHint,
			"created_at":       source.CreatedAt,
			"created_by":       createdBy,
			"last_received_at": source.LastReceivedAt,
			"leads_30d":        bySource[source.ID],
		}
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/LeadRouting", inertia.Props{
		"users":         userRows,
		"teams":         teams,
		"fields":        fields,
		"rules":         ruleRows,
		"fallbackOwner": settings.LeadFallbackOwnerID,
		"fallback30d":   byRule[-1],
		"intakeUrl":     urls.To(r, "/api/v1/leads"),
		"apiSources":    sourceRows,
	})
}

type RoutingForm struct {
	Order           []int64 `json:"order"`
	FallbackOwnerID *int64  `json:"fallback_owner_id"`
}

func (f *RoutingForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.FallbackOwnerID, rule.Exists("users", "id")))
}

// Update saves the order rules are tried in and who gets the leads no rule matches.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[RoutingForm]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.CheckActiveUser(r, "fallback_owner_id", form.FallbackOwnerID, settings.LeadFallbackOwnerID); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		for position, id := range form.Order {
			if _, err := model.Query[models.RoutingRule]().WhereEq("id", id).Update(tx, db.Values{"position": position}); err != nil {
				return err
			}
		}

		return model.Update(tx, settings, db.Values{"lead_fallback_owner_id": form.FallbackOwnerID})
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Lead routing saved", "color": "success"})

	return web.Back()
}
