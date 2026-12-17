package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// CheckDripCondition rejects a condition a drip email can't be saved with, keyed under condition.
func CheckDripCondition(rules models.SegmentRules, fields []SegmentField) error {
	if len(rules.Groups) == 0 {
		return invalid("condition", "Add a condition.")
	}

	return checkRulesUnder("condition", rules, fields)
}

func checkRulesUnder(key string, rules models.SegmentRules, fields []SegmentField) error {
	err := CheckRules(rules, fields)
	input, ok := err.(*web.InputError)
	if !ok {
		return err
	}
	keyed := validation.Errors{}
	for _, field := range input.Fields {
		field.Field = key + "." + field.Field
		keyed = append(keyed, field)
	}

	return &web.InputError{Fields: keyed}
}

// missingConditionField names a field the condition uses that no longer exists.
func missingConditionField(rules models.SegmentRules, fields []SegmentField) (string, bool) {
	for _, group := range rules.Groups {
		for _, condition := range group.Conditions {
			if _, ok := findField(fields, condition.Field); !ok {
				return condition.Field, true
			}
		}
	}

	return "", false
}

// dripConditionFilter is a segment condition where an empty value never matches, so those contacts get the default email.
func dripConditionFilter(field SegmentField, condition models.Condition, now time.Time) contactFilter {
	filter := conditionFilter(field, condition, now)
	if field.column == "" || !slices.Contains([]string{"not_in", "not_within", "false"}, condition.Operator) {
		return filter
	}

	return func(q *db.Query) *db.Query {
		q = q.WhereGroup(filter).WhereNotNull(field.column)
		if strings.HasPrefix(field.column, "custom_fields->") {
			q = q.WhereNe(field.column, "")
		}
		return q
	}
}

// pickDripVariant checks the email's condition against the contact as they are now. skip explains a condition that can't be checked.
func pickDripVariant(ctx context.Context, email *models.DripEmail, contactID int64, now time.Time) (variant models.DripVariant, skip string, err error) {
	fields, err := SegmentFields(ctx)
	if err != nil {
		return "", "", err
	}
	if _, missing := missingConditionField(email.Condition.V, fields); missing {
		return "", "The condition uses a field that was deleted.", nil
	}
	filter, err := rulesFilter(email.Condition.V, fields, now, dripConditionFilter)
	if err != nil {
		return "", "", err
	}
	matched, err := db.Table("contacts").WhereEq("id", contactID).Scope(filter).Exists(ctx)
	if err != nil {
		return "", "", err
	}
	if matched {
		return models.MatchedVariant, "", nil
	}

	return models.DefaultVariant, "", nil
}

func conditionProblems(email models.DripEmail, position int, fields []SegmentField) []string {
	problems := []string{}
	if CheckDripCondition(email.Condition.V, fields) != nil {
		problems = append(problems, fmt.Sprintf("Fix the condition on email %d.", position))
	}
	if email.VariantKind == models.SectionsVariant {
		if email.Template != nil && !HasSections(email.Template.HTML) {
			problems = append(problems, fmt.Sprintf("Add {{#matches}} or {{#default}} sections to the template for email %d.", position))
		}
		return problems
	}
	if email.VariantSubject == "" {
		problems = append(problems, fmt.Sprintf("Add a subject for contacts who match in email %d.", position))
	}
	if email.VariantTemplate == nil {
		problems = append(problems, fmt.Sprintf("Choose a template for contacts who match in email %d.", position))
	} else if !HasUnsubscribeLink(email.VariantTemplate.HTML) {
		problems = append(problems, fmt.Sprintf("Add an unsubscribe link to the template for contacts who match in email %d.", position))
	}

	return problems
}
