package actions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type RoutingFieldType string

const (
	SelectRoutingField RoutingFieldType = "select"
	NumberRoutingField RoutingFieldType = "number"
	TextRoutingField   RoutingFieldType = "text"
)

var routingOperators = map[RoutingFieldType][]string{
	SelectRoutingField: {"in", "not_in"},
	NumberRoutingField: {"gt", "lt", "eq"},
	TextRoutingField:   {"contains", "is", "ends_with"},
}

type RoutingOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type RoutingField struct {
	Value   string           `json:"value"`
	Label   string           `json:"label"`
	Type    RoutingFieldType `json:"type"`
	Options []RoutingOption  `json:"options"`
}

// RoutingFields is what routing conditions can test: the lead's source, contact fields, job title and email domain.
func RoutingFields(ctx context.Context) ([]RoutingField, error) {
	// Deleted sources stay listed so rules that name them still read right.
	sources, err := model.Query[models.LeadSource]().OrderBy("kind").OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	source := RoutingField{Value: "source", Label: "Source", Type: SelectRoutingField, Options: []RoutingOption{}}
	for _, item := range sources {
		label := item.Name
		if item.DeletedAt != nil {
			label += " (deleted)"
		}
		source.Options = append(source.Options, RoutingOption{Value: item.Value(), Label: label})
	}
	fields := []RoutingField{source}

	custom, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, field := range custom {
		routing := RoutingField{Value: field.Key, Label: field.Label, Options: []RoutingOption{}}
		switch field.Type {
		case models.DropdownField:
			routing.Type = SelectRoutingField
			for _, option := range field.Options.V {
				routing.Options = append(routing.Options, RoutingOption{Value: option, Label: option})
			}
		case models.NumberField:
			routing.Type = NumberRoutingField
		case models.TextField:
			routing.Type = TextRoutingField
		default:
			continue
		}
		fields = append(fields, routing)
	}

	return append(fields,
		RoutingField{Value: "job_title", Label: "Job title", Type: TextRoutingField, Options: []RoutingOption{}},
		RoutingField{Value: "email_domain", Label: "Email domain", Type: TextRoutingField, Options: []RoutingOption{}},
	), nil
}

// CheckRule rejects conditions on unknown fields or with values that don't fit, and a missing user or team.
func CheckRule(ctx context.Context, rule *models.RoutingRule) error {
	fields, err := RoutingFields(ctx)
	if err != nil {
		return err
	}

	if len(rule.Conditions.V) == 0 {
		return invalid("conditions", "Add at least one condition.")
	}
	for _, condition := range rule.Conditions.V {
		i := slices.IndexFunc(fields, func(field RoutingField) bool { return field.Value == condition.Field })
		if i < 0 {
			return invalid("conditions", "Pick a field for each condition.")
		}
		field := fields[i]
		if !slices.Contains(routingOperators[field.Type], condition.Operator) {
			return invalid("conditions", "Pick a comparison for "+field.Label+".")
		}
		if !conditionValueFits(field, condition.Value) {
			return invalid("conditions", "Fill in a value for each condition.")
		}
	}

	switch rule.Method {
	case models.RoundRobin:
		if rule.TeamID == nil {
			return invalid("team_id", "Choose a team.")
		}
		leads, err := db.Table("users").WhereEq("manager_id", *rule.TeamID).WhereEq("status", models.Active).Exists(ctx)
		if err != nil {
			return err
		}
		if !leads {
			return invalid("team_id", "Choose a team with active members.")
		}
		rule.UserID = nil
	case models.FixedUser:
		if rule.UserID == nil {
			return invalid("user_id", "Choose a user.")
		}
		active, err := db.Table("users").WhereEq("id", *rule.UserID).WhereEq("status", models.Active).Exists(ctx)
		if err != nil {
			return err
		}
		if !active {
			return invalid("user_id", "Choose an active user.")
		}
		rule.TeamID, rule.IncludeManager = nil, false
	}

	return nil
}

func conditionValueFits(field RoutingField, value any) bool {
	switch field.Type {
	case SelectRoutingField:
		values, ok := value.([]any)
		if !ok || len(values) == 0 {
			return false
		}
		for _, item := range values {
			text, ok := item.(string)
			if !ok || !slices.ContainsFunc(field.Options, func(option RoutingOption) bool { return option.Value == text }) {
				return false
			}
		}
		return true
	case NumberRoutingField:
		_, ok := value.(float64)
		return ok
	}
	text, ok := value.(string)

	return ok && text != ""
}

type RoutingTeam struct {
	ID      int64            `json:"id"`
	Name    string           `json:"name"`
	Manager map[string]any   `json:"manager"`
	Members []map[string]any `json:"members"`
}

// RoutingTeams is each user with active reports and everyone active below them, for round robin rules.
func RoutingTeams(ctx context.Context) ([]RoutingTeam, error) {
	managerIDs, err := db.Table("users").WhereEq("status", models.Active).WhereNotNull("manager_id").Distinct().Pluck[int64](ctx, "manager_id")
	if err != nil {
		return nil, err
	}
	managers, err := model.Query[models.User]().WhereIn("id", managerIDs).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	teams := make([]RoutingTeam, 0, len(managers))
	for _, manager := range managers {
		tree, err := models.TeamOf(ctx, manager.ID)
		if err != nil {
			return nil, err
		}
		members, err := model.Query[models.User]().WhereIn("id", tree[1:]).WhereEq("status", models.Active).OrderBy("name").Get(ctx)
		if err != nil {
			return nil, err
		}
		team := RoutingTeam{
			ID:      manager.ID,
			Name:    manager.Name + "'s team",
			Manager: map[string]any{"id": manager.ID, "name": manager.Name},
			Members: make([]map[string]any, len(members)),
		}
		if manager.Team != nil {
			team.Name = *manager.Team
		}
		for i, member := range members {
			team.Members[i] = map[string]any{"id": member.ID, "name": member.Name}
		}
		teams = append(teams, team)
	}

	return teams, nil
}

// RecentLeads counts leads received in the last 30 days by the key each one gives.
func RecentLeads[K comparable](ctx context.Context, key func(models.InboundLead) K) (map[K]int, error) {
	leads, err := model.Query[models.InboundLead]().
		WhereGe("received_at", date.Now(ctx).Add(-30*24*time.Hour)).
		Get(ctx)
	if err != nil {
		return nil, err
	}

	counts := map[K]int{}
	for _, lead := range leads {
		counts[key(lead)]++
	}

	return counts, nil
}
