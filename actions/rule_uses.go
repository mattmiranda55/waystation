package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ruleHolders are the columns that keep contact rules, with what people call the record that has them.
var ruleHolders = []struct{ table, column, name, label string }{
	{"lists", "rules", "name", "segment"},
	{"drip_emails", "condition", "subject", "drip email"},
	{"sales_templates", "rules", "name", "sales template"},
}

type savedRules struct {
	ID    int64                        `db:"id"`
	Name  string                       `db:"name"`
	Rules db.JSON[models.SegmentRules] `db:"rules"`
}

func savedRulesIn(ctx context.Context, table, column, name string) ([]savedRules, error) {
	return db.Table(table).Select("id", name+" as name", column+" as rules").WhereNotNull(column).OrderBy("id").Get[savedRules](ctx)
}

// ContactFieldUses names everything that stops working without the contact custom field.
func ContactFieldUses(ctx context.Context, field *models.CustomField) ([]string, error) {
	uses := []string{}
	if field.Entity != models.ContactField {
		return uses, nil
	}

	for _, holder := range ruleHolders {
		saved, err := savedRulesIn(ctx, holder.table, holder.column, holder.name)
		if err != nil {
			return nil, err
		}
		for _, row := range saved {
			if usesField(row.Rules.V, "custom."+field.Key) {
				uses = append(uses, holder.label+" "+row.Name)
			}
		}
	}

	drips, err := model.Query[models.DripCampaign]().WhereEq("date_field", field.Key).OrderBy("id").Pluck[string](ctx, "name")
	if err != nil {
		return nil, err
	}
	for _, name := range drips {
		uses = append(uses, "drip campaign "+name)
	}

	routing, err := model.Query[models.RoutingRule]().OrderBy("position").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, rule := range routing {
		if slices.ContainsFunc(rule.Conditions.V, func(condition models.RoutingCondition) bool { return condition.Field == field.Key }) {
			uses = append(uses, "lead routing rule "+rule.Name)
		}
	}

	forms, err := model.Query[models.Form]().WhereEq("kind", models.FormSource).WhereNull("deleted_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, form := range forms {
		if slices.ContainsFunc(form.Fields.V, func(added models.FormField) bool { return added.Key == field.Key }) {
			uses = append(uses, "form "+form.Name)
		}
	}

	return uses, nil
}

// InUse says what uses a record, for the message shown when it can't be deleted.
func InUse(uses []string) string {
	if len(uses) == 1 {
		return fmt.Sprintf("The %s uses it. Remove it there first.", uses[0])
	}
	if len(uses) == 2 {
		return fmt.Sprintf("The %s and the %s use it. Remove it there first.", uses[0], uses[1])
	}

	return fmt.Sprintf("The %s, the %s and %d more use it. Remove it there first.", uses[0], uses[1], len(uses)-2)
}

// SubscriptionTypeInUse says why the subscription type has to stay, or is empty when it can be deleted.
func SubscriptionTypeInUse(ctx context.Context, id int64) (string, error) {
	sent, err := db.Table("broadcasts").WhereEq("subscription_type_id", id).WhereNotNull("started_at").Exists(ctx)
	if err != nil {
		return "", err
	}
	if sent {
		return "Broadcasts were sent as this type, so its opt-outs have to stay.", nil
	}

	uses := []string{}
	for _, holder := range []struct{ table, label string }{{"broadcasts", "broadcast"}, {"drip_campaigns", "drip campaign"}} {
		names, err := db.Table(holder.table).WhereEq("subscription_type_id", id).OrderBy("id").Pluck[string](ctx, "name")
		if err != nil {
			return "", err
		}
		for _, name := range names {
			uses = append(uses, holder.label+" "+name)
		}
	}

	forms, err := model.Query[models.Form]().OrderBy("id").Get(ctx)
	if err != nil {
		return "", err
	}
	for _, form := range forms {
		if slices.ContainsFunc(form.Subscriptions.V, func(item models.FormSubscription) bool {
			return item.SubscriptionTypeID == id && item.Mode != models.NoOptIn
		}) {
			uses = append(uses, "form "+form.Name)
		}
	}
	if len(uses) == 0 {
		return "", nil
	}

	return InUse(uses), nil
}

func usesField(rules models.SegmentRules, field string) bool {
	return slices.ContainsFunc(rules.Groups, func(group models.ConditionGroup) bool {
		return slices.ContainsFunc(group.Conditions, func(condition models.Condition) bool { return condition.Field == field })
	})
}

// RenameTagInRules keeps saved rules matching the same contacts after a tag is renamed or merged into another.
func RenameTagInRules(ctx context.Context, from, to string) error {
	for _, holder := range ruleHolders {
		saved, err := savedRulesIn(ctx, holder.table, holder.column, holder.name)
		if err != nil {
			return err
		}
		for _, row := range saved {
			if !renameTag(&row.Rules.V, from, to) {
				continue
			}
			if _, err := db.Table(holder.table).WhereEq("id", row.ID).Update(ctx, db.Values{holder.column: row.Rules}); err != nil {
				return err
			}
		}
	}

	return nil
}

func renameTag(rules *models.SegmentRules, from, to string) bool {
	changed := false
	for _, group := range rules.Groups {
		for i, condition := range group.Conditions {
			names, ok := stringsOf(condition.Value)
			if condition.Field != "tags" || !ok || !slices.ContainsFunc(names, func(name string) bool { return strings.EqualFold(name, from) }) {
				continue
			}
			renamed := []string{}
			for _, name := range names {
				if strings.EqualFold(name, from) {
					name = to
				}
				if !slices.ContainsFunc(renamed, func(other string) bool { return strings.EqualFold(other, name) }) {
					renamed = append(renamed, name)
				}
			}
			group.Conditions[i].Value = renamed
			changed = true
		}
	}

	return changed
}
