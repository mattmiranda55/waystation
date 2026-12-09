package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

const (
	ViaHand          = "Added by hand"
	ViaHandRemoval   = "Removed by hand"
	ViaContactDelete = "Contact deleted"
	ViaSegmentRules  = "Segment rules"
	ViaImport        = "Import"
)

type FieldType string

const (
	TextType   FieldType = "text"
	SelectType FieldType = "select"
	TagsType   FieldType = "tags"
	NumberType FieldType = "number"
	DaysType   FieldType = "days"
	FlagType   FieldType = "flag"
)

var Operators = map[FieldType][]string{
	TextType:   {"contains", "is", "starts_with", "empty"},
	SelectType: {"in", "not_in"},
	TagsType:   {"any", "all", "none"},
	NumberType: {"gt", "lt", "eq"},
	DaysType:   {"within", "not_within"},
	FlagType:   {"true", "false"},
}

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// SegmentField is a contact attribute segment rules can test. expr is the SQL it reads, with args for its placeholders.
type SegmentField struct {
	Value   string    `json:"value"`
	Label   string    `json:"label"`
	Group   string    `json:"group"`
	Type    FieldType `json:"type"`
	Options []Option  `json:"options"`

	expr string
	args []any
}

// SegmentFields lists every field segment rules can use, with the choices for select and tag fields.
func SegmentFields(ctx context.Context) ([]SegmentField, error) {
	stages := make([]Option, len(models.LifecycleStages))
	for i, stage := range models.LifecycleStages {
		stages[i] = Option{Value: string(stage), Label: stage.Label()}
	}

	users, err := model.Query[models.User]().WhereNe("status", models.Invited).OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}
	owners := make([]Option, len(users))
	for i, user := range users {
		owners[i] = Option{Value: fmt.Sprint(user.ID), Label: user.Name}
	}

	tagNames, err := model.Query[models.Tag]().OrderBy("name").Pluck[string](ctx, "name")
	if err != nil {
		return nil, err
	}
	tags := make([]Option, len(tagNames))
	for i, name := range tagNames {
		tags[i] = Option{Value: name, Label: name}
	}

	fields := []SegmentField{
		{Value: "email", Label: "Email", Group: "Contact", Type: TextType, expr: "contacts.email"},
		{Value: "name", Label: "Name", Group: "Contact", Type: TextType, expr: "contacts.name"},
		{Value: "job_title", Label: "Job title", Group: "Contact", Type: TextType, expr: "contacts.job_title"},
		{Value: "lifecycle_stage", Label: "Lifecycle stage", Group: "Contact", Type: SelectType, Options: stages, expr: "contacts.lifecycle_stage::text"},
		{Value: "owner_id", Label: "Owner", Group: "Contact", Type: SelectType, Options: owners, expr: "contacts.owner_id::text"},
		{Value: "company.domain", Label: "Company domain", Group: "Contact", Type: TextType, expr: "(select companies.domain from companies where companies.id = contacts.company_id)"},
		{Value: "tags", Label: "Tags", Group: "Contact", Type: TagsType, Options: tags},
		{Value: "source", Label: "Source", Group: "Contact", Type: TextType, expr: "contacts.source"},
		{Value: "created_at", Label: "Created", Group: "Contact", Type: DaysType, expr: "contacts.created_at"},
		{Value: "last_activity_at", Label: "Last activity", Group: "Contact", Type: DaysType, expr: "contacts.last_activity_at"},
	}

	custom, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, field := range custom {
		segmentField := SegmentField{Value: "custom." + field.Key, Label: field.Label, Group: "Custom fields", args: []any{field.Key}}
		switch field.Type {
		case models.TextField:
			segmentField.Type, segmentField.expr = TextType, "contacts.custom_fields->>?"
		case models.NumberField:
			segmentField.Type, segmentField.expr = NumberType, "(contacts.custom_fields->>?)::numeric"
		case models.DateField:
			segmentField.Type, segmentField.expr = DaysType, "(contacts.custom_fields->>?)::date"
		case models.BooleanField:
			segmentField.Type, segmentField.expr = FlagType, "(contacts.custom_fields->>?)::boolean"
		case models.DropdownField:
			segmentField.Type, segmentField.expr = SelectType, "contacts.custom_fields->>?"
			for _, option := range field.Options.V {
				segmentField.Options = append(segmentField.Options, Option{Value: option, Label: option})
			}
		}
		fields = append(fields, segmentField)
	}

	for i := range fields {
		if fields[i].Options == nil {
			fields[i].Options = []Option{}
		}
	}

	return fields, nil
}

// CheckRules rejects rules a segment can't be saved with, naming the condition at fault.
func CheckRules(rules models.SegmentRules, fields []SegmentField) error {
	errors := validation.Errors{}
	fail := func(key, message string) {
		errors = append(errors, validation.Errors{{Field: key, Messages: []string{message}}}...)
	}

	if !validMatch(rules.Match) {
		fail("match", "Choose whether contacts match all or any of the groups.")
	}
	if len(rules.Groups) > 20 {
		fail("groups", "A segment can have up to 20 groups.")
	}

	for i, group := range rules.Groups {
		if !validMatch(group.Match) {
			fail(fmt.Sprintf("groups.%d", i), "Choose whether contacts match all or any of the conditions.")
		}
		if len(group.Conditions) == 0 || len(group.Conditions) > 20 {
			fail(fmt.Sprintf("groups.%d", i), "A group needs between 1 and 20 conditions.")
		}

		for j, condition := range group.Conditions {
			if message := conditionProblem(condition, fields); message != "" {
				fail(fmt.Sprintf("groups.%d.conditions.%d", i, j), message)
			}
		}
	}

	if len(errors) > 0 {
		return &web.InputError{Fields: errors}
	}

	return nil
}

func conditionProblem(condition models.Condition, fields []SegmentField) string {
	field, ok := findField(fields, condition.Field)
	if !ok {
		return "Choose a field."
	}
	if !slices.Contains(Operators[field.Type], condition.Operator) {
		return "Choose a comparison."
	}

	switch field.Type {
	case SelectType, TagsType:
		if values, ok := stringsOf(condition.Value); !ok || len(values) == 0 {
			return "Choose at least one value."
		}
	case TextType:
		if text, ok := condition.Value.(string); condition.Operator != "empty" && (!ok || strings.TrimSpace(text) == "") {
			return "Enter a value."
		}
	case NumberType:
		if _, ok := numberOf(condition.Value); !ok {
			return "Enter a number."
		}
	case DaysType:
		if days, ok := numberOf(condition.Value); !ok || days < 1 {
			return "Enter a number of days, 1 or more."
		}
	}

	return ""
}

// SegmentSQL turns the rules into a condition on the contacts table. Rules with no groups match no one.
// Incomplete conditions, like an empty list of values, compile literally so a preview works while someone edits.
func SegmentSQL(rules models.SegmentRules, fields []SegmentField, now time.Time) (string, []any, error) {
	if len(rules.Groups) == 0 {
		return "false", nil, nil
	}

	groups := []string{}
	args := []any{}
	for _, group := range rules.Groups {
		conditions := []string{}
		for _, condition := range group.Conditions {
			field, ok := findField(fields, condition.Field)
			if !ok || !slices.Contains(Operators[field.Type], condition.Operator) {
				return "", nil, invalid("groups", "Choose a field and a comparison for every condition.")
			}

			sql, conditionArgs := conditionSQL(field, condition, now)
			conditions = append(conditions, sql)
			args = append(args, conditionArgs...)
		}
		groups = append(groups, joinConditions(conditions, group.Match))
	}

	return joinConditions(groups, rules.Match), args, nil
}

func joinConditions(conditions []string, match models.Match) string {
	if len(conditions) == 0 {
		return map[models.Match]string{models.MatchAll: "true", models.MatchAny: "false"}[match]
	}

	return "(" + strings.Join(conditions, map[models.Match]string{models.MatchAll: " and ", models.MatchAny: " or "}[match]) + ")"
}

func conditionSQL(field SegmentField, condition models.Condition, now time.Time) (string, []any) {
	args := []any{}
	// expr adds the field's own placeholders each time the SQL reads the field.
	expr := func() string {
		args = append(args, field.args...)
		return field.expr
	}

	switch field.Type {
	case TextType:
		text, _ := condition.Value.(string)
		switch condition.Operator {
		case "contains":
			sql := expr() + " ilike ?"
			return sql, append(args, "%"+escapeLike(text)+"%")
		case "is":
			sql := "lower(" + expr() + ") = lower(?)"
			return sql, append(args, text)
		case "starts_with":
			sql := expr() + " ilike ?"
			return sql, append(args, escapeLike(text)+"%")
		default:
			return "coalesce(" + expr() + ", '') = ''", args
		}

	case SelectType:
		values, _ := stringsOf(condition.Value)
		if len(values) == 0 {
			return map[string]string{"in": "false", "not_in": "true"}[condition.Operator], nil
		}
		if condition.Operator == "in" {
			sql := expr() + " in (?)"
			return sql, append(args, db.In(values))
		}
		sql := "(" + expr() + " is null or " + expr() + " not in (?))"
		return sql, append(args, db.In(values))

	case TagsType:
		values, _ := stringsOf(condition.Value)
		names := []string{}
		for _, value := range values {
			if name := strings.ToLower(value); !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			return map[string]string{"any": "false", "all": "true", "none": "true"}[condition.Operator], nil
		}
		tagged := "from contact_tag join tags on tags.id = contact_tag.tag_id where contact_tag.contact_id = contacts.id and lower(tags.name) in (?)"
		switch condition.Operator {
		case "any":
			return "exists (select 1 " + tagged + ")", []any{db.In(names)}
		case "none":
			return "not exists (select 1 " + tagged + ")", []any{db.In(names)}
		default:
			return "(select count(distinct lower(tags.name)) " + tagged + ") = ?", []any{db.In(names), len(names)}
		}

	case NumberType:
		number, ok := numberOf(condition.Value)
		if !ok {
			return "false", nil
		}
		sql := expr() + map[string]string{"gt": " > ?", "lt": " < ?", "eq": " = ?"}[condition.Operator]
		return sql, append(args, number)

	case DaysType:
		days, ok := numberOf(condition.Value)
		if !ok {
			return "false", nil
		}
		since := now.Add(-time.Duration(days * float64(24*time.Hour)))
		if condition.Operator == "within" {
			sql := expr() + " >= ?"
			return sql, append(args, since)
		}
		sql := "(" + expr() + " is null or " + expr() + " < ?)"
		return sql, append(args, since)

	default:
		if condition.Operator == "true" {
			return expr() + " is true", args
		}
		return expr() + " is not true", args
	}
}

func findField(fields []SegmentField, value string) (SegmentField, bool) {
	index := slices.IndexFunc(fields, func(field SegmentField) bool { return field.Value == value })
	if index < 0 {
		return SegmentField{}, false
	}

	return fields[index], true
}

func validMatch(match models.Match) bool {
	return match == models.MatchAll || match == models.MatchAny
}

// stringsOf reads a list of strings from a decoded JSON value.
func stringsOf(value any) ([]string, bool) {
	switch value := value.(type) {
	case []string:
		return value, true
	case []any:
		values := make([]string, len(value))
		for i, item := range value {
			text, ok := item.(string)
			if !ok {
				return nil, false
			}
			values[i] = text
		}
		return values, true
	}

	return nil, false
}

func numberOf(value any) (float64, bool) {
	switch value := value.(type) {
	case float64:
		return value, true
	case int:
		return float64(value), true
	}

	return 0, false
}

func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

type SegmentPreview struct {
	Count         int             `json:"count"`
	TotalContacts int             `json:"total_contacts"`
	Suppressed    int             `json:"suppressed"`
	Sample        []SampleContact `json:"sample"`
}

type SampleContact struct {
	ID             int64                 `json:"id"`
	Name           string                `json:"name"`
	Email          string                `json:"email"`
	Company        *string               `json:"company"`
	LifecycleStage models.LifecycleStage `json:"lifecycle_stage"`
}

// PreviewSegment counts the contacts the rules match right now, with a few of the most recently active.
func PreviewSegment(ctx context.Context, rules models.SegmentRules, fields []SegmentField) (SegmentPreview, error) {
	where, args, err := SegmentSQL(rules, fields, date.Now(ctx))
	if err != nil {
		return SegmentPreview{}, err
	}

	matching := model.Query[models.Contact]().WhereRaw(where, args...)
	count, err := matching.Count(ctx)
	if err != nil {
		return SegmentPreview{}, err
	}
	total, err := model.Query[models.Contact]().Count(ctx)
	if err != nil {
		return SegmentPreview{}, err
	}
	suppressed, err := matching.WhereRaw("normalized_email in (select email from suppressions)").Count(ctx)
	if err != nil {
		return SegmentPreview{}, err
	}

	contacts, err := matching.With("company").OrderByRaw("last_activity_at desc nulls last").OrderBy("id").Limit(6).Get(ctx)
	if err != nil {
		return SegmentPreview{}, err
	}
	sample := make([]SampleContact, len(contacts))
	for i, contact := range contacts {
		sample[i] = SampleContact{ID: contact.ID, Name: contact.DisplayName(), Email: contact.Email, LifecycleStage: contact.LifecycleStage}
		if contact.Company != nil {
			sample[i].Company = &contact.Company.Name
		}
	}

	return SegmentPreview{Count: int(count), TotalContacts: int(total), Suppressed: int(suppressed), Sample: sample}, nil
}

// RefreshSegment brings the segment's members in line with its rules and records who joined and left.
func RefreshSegment(ctx context.Context, list *models.List) error {
	fields, err := SegmentFields(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	where, args, err := SegmentSQL(list.Rules.V, fields, now)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		members := db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)
		joining := db.Table("contacts").WhereRaw(where, args...).WhereNotIn("id", members)
		if err := addMembers(ctx, list.ID, joining, ViaSegmentRules, nil, now); err != nil {
			return err
		}

		matching := db.Table("contacts").Select("id").WhereRaw(where, args...)
		leaving := db.Table("contacts").WhereIn("id", members).WhereNotIn("id", matching)
		if err := removeMembers(ctx, list.ID, leaving, ViaSegmentRules, nil, now); err != nil {
			return err
		}

		return model.Update(ctx, list, db.Values{"computed_at": now})
	})
}

// RefreshSegments recomputes every segment, for the hourly schedule.
func RefreshSegments(ctx context.Context) error {
	segments, err := model.Query[models.List]().WhereEq("kind", models.SegmentList).Get(ctx)
	if err != nil {
		return err
	}

	for _, segment := range segments {
		if err := RefreshSegment(ctx, &segment); err != nil {
			return fmt.Errorf("refreshing segment %d: %w", segment.ID, err)
		}
	}

	return nil
}

// AddToList puts the contacts on a static list and returns how many weren't already on it.
func AddToList(ctx context.Context, list *models.List, contactIDs []int64, user *models.User) (int64, error) {
	var added int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		members := db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)
		joining := db.Table("contacts").WhereIn("id", contactIDs).WhereNotIn("id", members)

		count, err := joining.Count(ctx)
		if err != nil {
			return err
		}
		added = int64(count)

		return addMembers(ctx, list.ID, joining, ViaHand, &user.ID, date.Now(ctx))
	})

	return added, err
}

// RemoveFromList takes the contacts off a static list and returns how many were on it.
func RemoveFromList(ctx context.Context, list *models.List, contactIDs []int64, user *models.User) (int64, error) {
	var removed int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		members := db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)
		leaving := db.Table("contacts").WhereIn("id", contactIDs).WhereIn("id", members)

		count, err := leaving.Count(ctx)
		if err != nil {
			return err
		}
		removed = int64(count)

		return removeMembers(ctx, list.ID, leaving, ViaHandRemoval, &user.ID, date.Now(ctx))
	})

	return removed, err
}

// DeleteContact records the contact leaving each of its lists, then deletes it.
func DeleteContact(ctx context.Context, contact *models.Contact, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		leaving := db.Table("list_members").
			Join("contacts", "contacts.id", "=", "list_members.contact_id").
			SelectRaw("list_members.list_id, contacts.id, contacts.name, contacts.email, ?, ?, cast(? as bigint), cast(? as timestamp)",
				string(models.Left), ViaContactDelete, user.ID, date.Now(ctx)).
			WhereEq("list_members.contact_id", contact.ID)
		if _, err := db.Table("list_events").InsertUsing(ctx, eventColumns, leaving); err != nil {
			return err
		}

		return model.Delete(ctx, contact)
	})
}

var eventColumns = []string{"list_id", "contact_id", "contact_name", "contact_email", "action", "via", "user_id", "at"}

// addMembers adds the contacts the query matches to the list, with a joined event for each.
func addMembers(ctx context.Context, listID int64, contacts *db.Query, via string, userID *int64, now time.Time) error {
	events := contacts.SelectRaw("cast(? as bigint), id, name, email, ?, ?, cast(? as bigint), cast(? as timestamp)", listID, string(models.Joined), via, userID, now)
	if _, err := db.Table("list_events").InsertUsing(ctx, eventColumns, events); err != nil {
		return err
	}

	members := contacts.SelectRaw("cast(? as bigint), id, cast(? as timestamp)", listID, now)
	_, err := db.Table("list_members").InsertUsing(ctx, []string{"list_id", "contact_id", "joined_at"}, members)

	return err
}

// removeMembers takes the contacts the query matches off the list, with a left event for each.
func removeMembers(ctx context.Context, listID int64, contacts *db.Query, via string, userID *int64, now time.Time) error {
	events := contacts.SelectRaw("cast(? as bigint), id, name, email, ?, ?, cast(? as bigint), cast(? as timestamp)", listID, string(models.Left), via, userID, now)
	if _, err := db.Table("list_events").InsertUsing(ctx, eventColumns, events); err != nil {
		return err
	}

	_, err := db.Table("list_members").
		WhereEq("list_id", listID).
		WhereIn("contact_id", contacts.Select("id")).
		Delete(ctx)

	return err
}
