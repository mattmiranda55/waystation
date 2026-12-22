package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/support/order"
)

const (
	ViaHand          = "Added by hand"
	ViaHandRemoval   = "Removed by hand"
	ViaContactDelete = "Contact deleted"
	ViaSegmentRules  = "Segment rules"
	ViaImport        = "Import"
	ViaLeadRejected  = "Lead rejected"
	ViaLeadRestored  = "Lead moved back"
)

type FieldType string

const (
	TextType   FieldType = "text"
	SelectType FieldType = "select"
	TagsType   FieldType = "tags"
	NumberType FieldType = "number"
	DaysType   FieldType = "days"
	FlagType   FieldType = "flag"
	EmailType  FieldType = "email"
)

var Operators = map[FieldType][]string{
	TextType:   {"contains", "is", "starts_with", "empty"},
	SelectType: {"in", "not_in"},
	TagsType:   {"any", "all", "none"},
	NumberType: {"gt", "lt", "eq"},
	DaysType:   {"within", "not_within"},
	FlagType:   {"true", "false"},
	EmailType:  {"opened", "not_opened", "clicked"},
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

	// column is the contacts column, or JSON path, the field reads.
	column string
	// engaged builds the filter for an email activity field, which reads no column.
	engaged func(condition models.Condition, now time.Time) contactFilter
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
		{Value: "email", Label: "Email", Group: "Contact", Type: TextType, column: "email"},
		{Value: "name", Label: "Name", Group: "Contact", Type: TextType, column: "name"},
		{Value: "job_title", Label: "Job title", Group: "Contact", Type: TextType, column: "job_title"},
		{Value: "lifecycle_stage", Label: "Lifecycle stage", Group: "Contact", Type: SelectType, Options: stages, column: "lifecycle_stage"},
		{Value: "owner_id", Label: "Owner", Group: "Contact", Type: SelectType, Options: owners, column: "owner_id"},
		{Value: "company.domain", Label: "Company domain", Group: "Contact", Type: TextType, column: "domain"},
		{Value: "tags", Label: "Tags", Group: "Contact", Type: TagsType, Options: tags},
		{Value: "source", Label: "Source", Group: "Contact", Type: TextType, column: "source"},
		{Value: "created_at", Label: "Created", Group: "Contact", Type: DaysType, column: "created_at"},
		{Value: "last_activity_at", Label: "Last activity", Group: "Contact", Type: DaysType, column: "last_activity_at"},
	}

	custom, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, field := range custom {
		segmentField := SegmentField{Value: "custom." + field.Key, Label: field.Label, Group: "Custom fields", column: "custom_fields->" + field.Key}
		switch field.Type {
		case models.TextField:
			segmentField.Type = TextType
		case models.NumberField:
			segmentField.Type = NumberType
		case models.DateField:
			segmentField.Type = DaysType
		case models.BooleanField:
			segmentField.Type = FlagType
		case models.DropdownField:
			segmentField.Type = SelectType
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
	problems := validation.Errors{}
	fail := func(key, message string) {
		problems = append(problems, validation.Errors{{Field: key, Messages: []string{message}}}...)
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

	if len(problems) > 0 {
		return &web.InputError{Fields: problems}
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
	case SelectType, TagsType, EmailType:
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

type contactFilter = func(q *db.Query) *db.Query

func matchNone(q *db.Query) *db.Query { return q.WhereNull("contacts.id") }

func matchAll(q *db.Query) *db.Query { return q.WhereNotNull("contacts.id") }

// SegmentFilter turns the rules into conditions on the contacts table. Rules with no groups match no one.
// Incomplete conditions, like an empty list of values, still compile so a preview works while someone edits.
func SegmentFilter(rules models.SegmentRules, fields []SegmentField, now time.Time) (contactFilter, error) {
	return rulesFilter(rules, fields, now, func(field SegmentField, condition models.Condition, now time.Time) contactFilter {
		if field.engaged != nil {
			return field.engaged(condition, now)
		}
		return conditionFilter(field, condition, now)
	})
}

func rulesFilter(rules models.SegmentRules, fields []SegmentField, now time.Time, build func(SegmentField, models.Condition, time.Time) contactFilter) (contactFilter, error) {
	if len(rules.Groups) == 0 {
		return matchNone, nil
	}

	groups := []contactFilter{}
	for _, group := range rules.Groups {
		conditions := []contactFilter{}
		for _, condition := range group.Conditions {
			field, ok := findField(fields, condition.Field)
			if !ok || !slices.Contains(Operators[field.Type], condition.Operator) {
				return nil, invalid("groups", "Choose a field and a comparison for every condition.")
			}
			conditions = append(conditions, build(field, condition, now))
		}
		groups = append(groups, joinFilters(conditions, group.Match))
	}

	return joinFilters(groups, rules.Match), nil
}

func joinFilters(filters []contactFilter, match models.Match) contactFilter {
	if len(filters) == 0 {
		if match == models.MatchAny {
			return matchNone
		}
		return matchAll
	}

	return func(q *db.Query) *db.Query {
		return q.WhereGroup(func(group *db.Query) *db.Query {
			for _, filter := range filters {
				if match == models.MatchAny {
					group = group.OrWhereGroup(filter)
				} else {
					group = group.WhereGroup(filter)
				}
			}
			return group
		})
	}
}

func conditionFilter(field SegmentField, condition models.Condition, now time.Time) contactFilter {
	switch field.Type {
	case TextType:
		text, _ := condition.Value.(string)
		var filter contactFilter
		switch condition.Operator {
		case "contains":
			filter = func(q *db.Query) *db.Query { return q.WhereLike(field.column, "%"+text+"%", false) }
		case "is":
			filter = func(q *db.Query) *db.Query { return q.WhereLike(field.column, text, false) }
		case "starts_with":
			filter = func(q *db.Query) *db.Query { return q.WhereLike(field.column, text+"%", false) }
		default:
			if field.Value == "company.domain" {
				return func(q *db.Query) *db.Query {
					blank := db.Table("companies").Select("id").WhereGroup(func(q *db.Query) *db.Query {
						return q.WhereNull("domain").OrWhereEq("domain", "")
					})
					return q.WhereNull("company_id").OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereIn("company_id", blank) })
				}
			}
			return func(q *db.Query) *db.Query { return q.WhereNull(field.column).OrWhereEq(field.column, "") }
		}
		if field.Value == "company.domain" {
			return func(q *db.Query) *db.Query {
				return q.WhereIn("company_id", filter(db.Table("companies").Select("id")))
			}
		}
		return filter

	case SelectType:
		values, _ := stringsOf(condition.Value)
		var list any = values
		if field.Value == "owner_id" {
			ids := []int64{}
			for _, value := range values {
				if id, err := strconv.ParseInt(value, 10, 64); err == nil {
					ids = append(ids, id)
				}
			}
			list = ids
		}
		if condition.Operator == "in" {
			return func(q *db.Query) *db.Query { return q.WhereIn(field.column, list) }
		}
		return func(q *db.Query) *db.Query {
			return q.WhereNull(field.column).OrWhereGroup(func(q *db.Query) *db.Query { return q.WhereNotIn(field.column, list) })
		}

	case TagsType:
		values, _ := stringsOf(condition.Value)
		names := []string{}
		for _, value := range values {
			if name := strings.ToLower(value); !slices.Contains(names, name) {
				names = append(names, name)
			}
		}
		tagged := func(names []string) *db.Query {
			return db.Table("contact_tag").
				Join("tags", "tags.id", "=", "contact_tag.tag_id").
				WhereColumn("contact_tag.contact_id", "=", "contacts.id").
				WhereIn("tags.normalized_name", names)
		}
		switch condition.Operator {
		case "any":
			return func(q *db.Query) *db.Query { return q.WhereExists(tagged(names)) }
		case "none":
			return func(q *db.Query) *db.Query { return q.WhereNotExists(tagged(names)) }
		default:
			return func(q *db.Query) *db.Query {
				for _, name := range names {
					q = q.WhereExists(tagged([]string{name}))
				}
				return q
			}
		}

	case NumberType:
		number, ok := numberOf(condition.Value)
		if !ok {
			return matchNone
		}
		operator := map[string]string{"gt": ">", "lt": "<", "eq": "="}[condition.Operator]
		return func(q *db.Query) *db.Query { return q.Where(field.column, operator, number) }

	case DaysType:
		days, ok := numberOf(condition.Value)
		if !ok {
			return matchNone
		}
		var since any = now.Add(-time.Duration(days * float64(24*time.Hour)))
		if strings.HasPrefix(field.column, "custom_fields->") {
			since = since.(time.Time).Format(time.DateOnly)
		}
		if condition.Operator == "within" {
			return func(q *db.Query) *db.Query { return q.WhereGe(field.column, since) }
		}
		return func(q *db.Query) *db.Query { return q.WhereNull(field.column).OrWhereLt(field.column, since) }

	default:
		if condition.Operator == "true" {
			return func(q *db.Query) *db.Query { return q.WhereEq(field.column, true) }
		}
		return func(q *db.Query) *db.Query { return q.WhereNull(field.column).OrWhereNe(field.column, true) }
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
	filter, err := SegmentFilter(rules, fields, date.Now(ctx))
	if err != nil {
		return SegmentPreview{}, err
	}

	matching := model.Query[models.Contact]().WhereNull("hidden_at").WhereIn("id", db.Table("contacts").Select("id").Scope(filter))
	count, err := matching.Count(ctx)
	if err != nil {
		return SegmentPreview{}, err
	}
	total, err := model.Query[models.Contact]().WhereNull("hidden_at").Count(ctx)
	if err != nil {
		return SegmentPreview{}, err
	}
	suppressed, err := matching.WhereIn("normalized_email", db.Table("suppressions").Select("email")).Count(ctx)
	if err != nil {
		return SegmentPreview{}, err
	}

	contacts, err := order.NullsLast(matching.With("company"), "last_activity_at", db.Desc).OrderBy("id").Limit(6).Get(ctx)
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
	fields, err := SegmentRuleFields(ctx)
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	filter, err := SegmentFilter(list.Rules.V, fields, now)
	if err != nil {
		return err
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		members := db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)
		joining := db.Table("contacts").Scope(filter).WhereNotIn("id", members)
		if err := addMembers(ctx, list.ID, joining, ViaSegmentRules, nil, now); err != nil {
			return err
		}

		matching := db.Table("contacts").Select("id").WhereNull("hidden_at").Scope(filter)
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

	// One broken segment doesn't hold up the rest.
	var failed error
	for _, segment := range segments {
		if err := RefreshSegment(ctx, &segment); err != nil {
			failed = errors.Join(failed, fmt.Errorf("refreshing segment %d: %w", segment.ID, err))
		}
	}

	return failed
}

// AddToList puts the contacts on a static list and returns how many weren't already on it.
func AddToList(ctx context.Context, list *models.List, contactIDs []int64, user *models.User) (int64, error) {
	var added int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		members := db.Table("list_members").Select("contact_id").WhereEq("list_id", list.ID)
		joining := db.Table("contacts").WhereNull("hidden_at").WhereIn("id", contactIDs).WhereNotIn("id", members)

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

// DeleteContact records the contact leaving each of its lists and the deletion itself, then deletes it. Audience
// analytics read the deletion so past contact totals stay right.
func DeleteContact(ctx context.Context, contact *models.Contact, user *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		listIDs, err := db.Table("list_members").WhereEq("contact_id", contact.ID).Pluck[int64](ctx, "list_id")
		if err != nil {
			return err
		}
		events := []db.Values{}
		for _, listID := range listIDs {
			events = append(events, listEvent(listID, listContact{ID: contact.ID, Name: contact.Name, Email: contact.Email}, models.Left, ViaContactDelete, &user.ID, date.Now(ctx)))
		}
		if len(events) > 0 {
			if err := db.Table("list_events").Insert(ctx, events...); err != nil {
				return err
			}
		}
		// Hidden contacts were never in the totals, so deleting one doesn't change them.
		if contact.HiddenAt == nil {
			if err := db.Table("contact_deletions").Insert(ctx, db.Values{
				"contact_id": contact.ID, "contact_created_at": contact.CreatedAt, "deleted_at": date.Now(ctx),
			}); err != nil {
				return err
			}
		}

		return model.Delete(ctx, contact)
	})
}

type listContact struct {
	ID    int64   `db:"id"`
	Name  *string `db:"name"`
	Email string  `db:"email"`
}

func listEvent(listID int64, contact listContact, action models.ListAction, via string, userID *int64, at time.Time) db.Values {
	return db.Values{
		"list_id": listID, "contact_id": contact.ID, "contact_name": contact.Name, "contact_email": contact.Email,
		"action": string(action), "via": via, "user_id": userID, "at": at,
	}
}

// addMembers adds the contacts the query matches to the list, with a joined event for each, a chunk at a time.
// They're enrolled in the list's running drip campaigns. Hidden contacts are left out.
func addMembers(ctx context.Context, listID int64, contacts *db.Query, via string, userID *int64, now time.Time) error {
	for rows, err := range contacts.WhereNull("hidden_at").Select("id", "name", "email").ChunkByID[listContact](ctx, 500, "id") {
		if err != nil {
			return err
		}
		events := make([]db.Values, len(rows))
		members := make([]db.Values, len(rows))
		ids := make([]int64, len(rows))
		for i, row := range rows {
			events[i] = listEvent(listID, row, models.Joined, via, userID, now)
			members[i] = db.Values{"list_id": listID, "contact_id": row.ID, "joined_at": now}
			ids[i] = row.ID
		}
		if err := db.Table("list_events").Insert(ctx, events...); err != nil {
			return err
		}
		if err := db.Table("list_members").Insert(ctx, members...); err != nil {
			return err
		}
		if err := enrollJoined(ctx, listID, ids, now); err != nil {
			return err
		}
	}

	return nil
}

// removeMembers takes the contacts the query matches off the list, with a left event for each, a chunk at a time.
func removeMembers(ctx context.Context, listID int64, contacts *db.Query, via string, userID *int64, now time.Time) error {
	for rows, err := range contacts.Select("id", "name", "email").ChunkByID[listContact](ctx, 500, "id") {
		if err != nil {
			return err
		}
		events := make([]db.Values, len(rows))
		ids := make([]int64, len(rows))
		for i, row := range rows {
			events[i] = listEvent(listID, row, models.Left, via, userID, now)
			ids[i] = row.ID
		}
		if err := db.Table("list_events").Insert(ctx, events...); err != nil {
			return err
		}
		if _, err := db.Table("list_members").WhereEq("list_id", listID).WhereIn("contact_id", ids).Delete(ctx); err != nil {
			return err
		}
		if err := endLeaving(ctx, listID, ids, now); err != nil {
			return err
		}
	}

	return nil
}
