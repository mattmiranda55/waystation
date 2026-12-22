package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Submission is the fields a lead source sent, in the order it sent them.
type Submission struct {
	Keys   []string
	Values map[string]any
	// Labels names fields the way the form showed them, over the custom field labels.
	Labels map[string]string
}

// LeadOptions is what a form adds to a submission: where it was sent from and what joining means.
type LeadOptions struct {
	// Stage is the lifecycle stage for new contacts. Leave it empty for Lead.
	Stage     models.LifecycleStage
	PageURL   *string
	Referrer  *string
	IPAddress *string
	ListID    *int64
	OptIns    []int64
}

// ViaForm is how list history and subscription changes name signup forms.
const ViaForm = "Signup form"

// ParseSubmission reads a JSON object and keeps its key order, so the lead inbox lists fields as they were sent.
func ParseSubmission(body []byte) (Submission, error) {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return Submission{}, fmt.Errorf("actions: a lead must be a JSON object")
	}

	submission := Submission{Values: map[string]any{}}
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return Submission{}, err
		}
		key := token.(string)
		var value any
		if err := decoder.Decode(&value); err != nil {
			return Submission{}, err
		}
		if _, seen := submission.Values[key]; !seen {
			submission.Keys = append(submission.Keys, key)
		}
		submission.Values[key] = value
	}

	return submission, nil
}

func (s Submission) text(key string) string {
	switch value := s.Values[key].(type) {
	case nil:
		return ""
	case string:
		return strings.TrimSpace(strings.ReplaceAll(value, "\x00", ""))
	case json.Number:
		return value.String()
	case bool:
		if value {
			return "Yes"
		}
		return "No"
	default:
		encoded, _ := json.Marshal(value)
		return string(encoded)
	}
}

// tooLong names a value that's longer than the contact or company column it fills.
func (s Submission) tooLong() string {
	for _, key := range []string{"email", "name", "job_title", "company"} {
		if utf8.RuneCountInString(s.text(key)) > maxText {
			return key
		}
	}
	if utf8.RuneCountInString(s.name()) > maxText {
		return "first_name"
	}

	return ""
}

func (s Submission) name() string {
	if name := s.text("name"); name != "" {
		return name
	}

	return strings.TrimSpace(s.text("first_name") + " " + s.text("last_name"))
}

var leadFieldLabels = map[string]string{"job_title": "Job title", "company": "Company", "phone": "Phone"}

// ReceiveLead creates or updates the contact by normalized email, routes it to an owner and adds it to the lead inbox.
func ReceiveLead(ctx context.Context, source *models.LeadSource, submission Submission, options LeadOptions) (models.InboundLead, error) {
	email := models.NormalizeEmail(submission.text("email"))
	if email == "" {
		return models.InboundLead{}, invalid("email", "Send the lead's email address.")
	}
	if !validEmail(email) {
		return models.InboundLead{}, invalid("email", "Send a valid email address.")
	}
	if key := submission.tooLong(); key != "" {
		return models.InboundLead{}, invalid(key, fmt.Sprintf("Keep this under %d characters.", maxText))
	}

	customFields, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).Get(ctx)
	if err != nil {
		return models.InboundLead{}, err
	}
	fieldsByKey := map[string]models.CustomField{}
	for _, field := range customFields {
		fieldsByKey[field.Key] = field
	}

	submitted := []models.LeadField{}
	customValues := map[string]any{}
	for _, key := range submission.Keys {
		text := submission.text(key)
		if text == "" || key == "email" || key == "name" || (submission.Labels[key] == "" && (key == "first_name" || key == "last_name")) {
			continue
		}
		label := leadFieldLabels[key]
		if field, ok := fieldsByKey[key]; ok {
			label = field.Label
			if value, problem := customValue(field, text); problem == "" {
				customValues[key] = value
			}
		}
		if submission.Labels[key] != "" {
			label = submission.Labels[key]
		}
		if label == "" {
			label = humanize(key)
		}
		submitted = append(submitted, models.LeadField{Key: key, Label: label, Value: text})
	}

	var lead models.InboundLead
	err = db.Transaction(ctx, func(ctx context.Context) error {
		now := date.Now(ctx)
		contact, err := model.Query[models.Contact]().WhereEq("normalized_email", email).LockForUpdate().First(ctx)
		existing := err == nil
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if !existing {
			stage := options.Stage
			if stage == "" {
				stage = models.Lead
			}
			contact = models.Contact{
				Email:           submission.text("email"),
				NormalizedEmail: email,
				LifecycleStage:  stage,
				Source:          &source.Name,
				CustomFields:    db.NewJSON(map[string]any{}),
			}
		}

		// model.Update skips values the model already has, so changes are saved through an untouched copy.
		stored := contact
		changes := db.Values{}
		if name := submission.name(); name != "" && blank(contact.Name) {
			contact.Name = &name
			changes["name"] = name
		}
		if title := submission.text("job_title"); title != "" && blank(contact.JobTitle) {
			contact.JobTitle = &title
			changes["job_title"] = title
		}
		if len(customValues) > 0 {
			merged := maps.Clone(contact.CustomFields.V)
			if merged == nil {
				merged = map[string]any{}
			}
			// Anyone can submit a public form with someone else's address, so forms never replace what's there.
			// API sources sign in with a key and can.
			if source.Kind == models.FormSource {
				maps.DeleteFunc(customValues, func(key string, _ any) bool {
					saved, ok := merged[key]
					return ok && saved != nil && saved != ""
				})
			}
			if len(customValues) > 0 {
				maps.Copy(merged, customValues)
				contact.CustomFields = db.NewJSON(merged)
				changes["custom_fields"] = contact.CustomFields
			}
		}

		lead = models.InboundLead{
			LeadSourceID: source.ID,
			Existing:     existing,
			Fields:       db.NewJSON(submitted),
			ReceivedAt:   now,
			PageURL:      options.PageURL,
			Referrer:     options.Referrer,
			IPAddress:    options.IPAddress,
		}
		if existing && contact.OwnerID != nil {
			active, err := model.Query[models.User]().WhereEq("id", *contact.OwnerID).WhereEq("status", models.Active).Exists(ctx)
			if err != nil {
				return err
			}
			if active {
				lead.Routing = models.ExistingOwner
			}
		}
		if lead.Routing == "" {
			owner, rule, err := routeLead(ctx, routingValues(source, &contact))
			if err != nil {
				return err
			}
			contact.OwnerID = owner
			changes["owner_id"] = owner
			lead.Routing = models.RoutedFallback
			if rule != nil {
				lead.Routing, lead.RoutingRuleID, lead.RoutingLabel = models.RoutedByRule, &rule.ID, &rule.Name
			}
		}

		if contact.CompanyID == nil {
			companyID, err := leadCompany(ctx, email, submission.text("company"), contact.OwnerID)
			if err != nil {
				return err
			}
			contact.CompanyID = companyID
			if companyID != nil {
				changes["company_id"] = companyID
			}
		}

		activity := "Lead from " + source.Name
		if existing {
			if len(changes) > 0 {
				if err := model.Update(ctx, &stored, changes); err != nil {
					return err
				}
				if _, routed := changes["owner_id"]; routed && contact.OwnerID != nil {
					if err := handOver(ctx, []int64{contact.ID}, *contact.OwnerID); err != nil {
						return err
					}
				}
			}
			if err := TouchActivity(ctx, contact.ID, activity, now); err != nil {
				return err
			}
		} else {
			contact.LastActivity, contact.LastActivityAt = &activity, &now
			if err := model.Create(ctx, &contact); err != nil {
				return err
			}
			if err := RecordLifecycleChange(ctx, &contact, nil, nil); err != nil {
				return err
			}
		}

		lead.ContactID = contact.ID
		if err := model.Create(ctx, &lead); err != nil {
			return err
		}
		if err := syncHidden(ctx, []int64{contact.ID}, nil); err != nil {
			return err
		}
		if options.ListID != nil {
			members := db.Table("list_members").Select("contact_id").WhereEq("list_id", *options.ListID)
			joining := db.Table("contacts").WhereEq("id", contact.ID).WhereNotIn("id", members)
			if err := addMembers(ctx, *options.ListID, joining, ViaForm, nil, now); err != nil {
				return err
			}
		}
		for _, typeID := range options.OptIns {
			if err := SetSubscription(ctx, contact.ID, typeID, true, ViaForm); err != nil {
				return err
			}
		}

		// A query update leaves updated_at alone, so a form keeps showing when it was last edited.
		source.LastReceivedAt = &now
		_, err = db.Table("lead_sources").WhereEq("id", source.ID).Update(ctx, db.Values{"last_received_at": now})
		if err != nil {
			return err
		}

		if err := NotifySlack(ctx, models.SlackLeadCreated, lead.ID, ""); err != nil {
			return err
		}
		if lead.Routing != models.ExistingOwner && contact.OwnerID != nil {
			if err := notifyLeads(ctx, *contact.OwnerID, []int64{contact.ID}); err != nil {
				return err
			}
			return NotifySlack(ctx, models.SlackLeadAssigned, lead.ID, "")
		}

		return nil
	})

	return lead, err
}

func blank(value *string) bool {
	return value == nil || strings.TrimSpace(*value) == ""
}

// leadCompany finds the company the lead named, or creates it for the lead's owner, or matches the email's domain.
func leadCompany(ctx context.Context, email, name string, ownerID *int64) (*int64, error) {
	if name == "" {
		return companyForEmail(ctx, email)
	}

	company, err := model.Query[models.Company]().WhereEq("normalized_name", strings.ToLower(name)).OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		company = models.Company{Name: name, OwnerID: ownerID, CustomFields: db.NewJSON(map[string]any{})}
		err = model.Create(ctx, &company)
	}
	if err != nil {
		return nil, err
	}

	return &company.ID, nil
}

func humanize(key string) string {
	words := strings.Join(strings.FieldsFunc(key, func(r rune) bool { return r == '_' || r == '-' || r == ' ' }), " ")
	if words == "" {
		return key
	}

	return strings.ToUpper(words[:1]) + words[1:]
}

// routingValues is what routing conditions compare: the source, the email's domain, the job title and contact fields.
func routingValues(source *models.LeadSource, contact *models.Contact) map[string]any {
	values := maps.Clone(contact.CustomFields.V)
	if values == nil {
		values = map[string]any{}
	}
	values["source"] = source.Value()
	_, domain, _ := strings.Cut(contact.NormalizedEmail, "@")
	values["email_domain"] = domain
	if contact.JobTitle != nil {
		values["job_title"] = *contact.JobTitle
	}

	return values
}

// routeLead tries the active rules in order and returns the owner from the first that matches and has someone to
// assign. When none does, the lead goes to the fallback owner, or stays unowned if there's none.
func routeLead(ctx context.Context, values map[string]any) (*int64, *models.RoutingRule, error) {
	rules, err := model.Query[models.RoutingRule]().WhereEq("active", true).OrderBy("position").LockForUpdate().Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	now := date.Now(ctx)
	for _, rule := range rules {
		if !RuleMatches(rule, values) {
			continue
		}
		owner, err := ruleOwner(ctx, &rule)
		if err != nil {
			return nil, nil, err
		}
		if owner == nil {
			continue
		}
		if err := model.Update(ctx, &rule, db.Values{"last_assigned_id": owner, "last_matched_at": now}); err != nil {
			return nil, nil, err
		}

		return owner, &rule, nil
	}

	settings, err := models.CurrentSettings(ctx)
	if err != nil || settings.LeadFallbackOwnerID == nil {
		return nil, nil, err
	}
	active, err := model.Query[models.User]().WhereEq("id", *settings.LeadFallbackOwnerID).WhereEq("status", models.Active).Exists(ctx)
	if err != nil || !active {
		return nil, nil, err
	}

	return settings.LeadFallbackOwnerID, nil, nil
}

// ruleOwner picks the rule's user, or the next active member of its team after the one it picked last.
func ruleOwner(ctx context.Context, rule *models.RoutingRule) (*int64, error) {
	// The rule's user or team manager column is cleared if that user is ever deleted.
	candidates := []int64{}
	switch {
	case rule.Method == models.FixedUser && rule.UserID != nil:
		candidates = append(candidates, *rule.UserID)
	case rule.Method == models.RoundRobin && rule.TeamID != nil:
		team, err := models.TeamOf(ctx, *rule.TeamID)
		if err != nil {
			return nil, err
		}
		candidates = team[1:]
		if rule.IncludeManager {
			candidates = team
		}
	}
	if len(candidates) == 0 {
		return nil, nil
	}

	active, err := db.Table("users").WhereIn("id", candidates).WhereEq("status", models.Active).OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil || len(active) == 0 {
		return nil, err
	}
	next := active[0]
	if rule.LastAssignedID != nil {
		if i := slices.IndexFunc(active, func(id int64) bool { return id > *rule.LastAssignedID }); i >= 0 {
			next = active[i]
		}
	}

	return &next, nil
}

// RuleMatches checks the rule's conditions against a lead's values. A missing value matches only "is none of".
func RuleMatches(rule models.RoutingRule, values map[string]any) bool {
	for _, condition := range rule.Conditions.V {
		matched := conditionMatches(condition, values[condition.Field])
		if rule.Match == models.MatchAny && matched {
			return true
		}
		if rule.Match == models.MatchAll && !matched {
			return false
		}
	}

	return rule.Match == models.MatchAll
}

func conditionMatches(condition models.RoutingCondition, value any) bool {
	switch condition.Operator {
	case "in", "not_in":
		options, _ := condition.Value.([]any)
		found := value != nil && slices.ContainsFunc(options, func(option any) bool {
			return strings.EqualFold(fmt.Sprint(option), fmt.Sprint(value))
		})
		return found == (condition.Operator == "in")
	case "gt", "lt", "eq":
		want, ok := number(condition.Value)
		got, isNumber := number(value)
		if !ok || !isNumber {
			return false
		}
		return condition.Operator == "gt" && got > want || condition.Operator == "lt" && got < want || condition.Operator == "eq" && got == want
	case "contains", "is", "ends_with":
		want := strings.ToLower(fmt.Sprint(condition.Value))
		got, ok := value.(string)
		if !ok {
			return false
		}
		got = strings.ToLower(got)
		return condition.Operator == "contains" && strings.Contains(got, want) ||
			condition.Operator == "is" && got == want ||
			condition.Operator == "ends_with" && strings.HasSuffix(got, want)
	}

	panic("actions: unknown routing operator " + condition.Operator)
}

func number(value any) (float64, bool) {
	switch value := value.(type) {
	case float64:
		return value, true
	case json.Number:
		parsed, err := value.Float64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseFloat(strings.ReplaceAll(value, ",", ""), 64)
		return parsed, err == nil
	}

	return 0, false
}
