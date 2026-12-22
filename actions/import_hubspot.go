package actions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// HubSpotParts are what a HubSpot import can bring in, in the order it brings them.
var HubSpotParts = []string{"owners", "properties", "companies", "contacts", "notes", "lists"}

const (
	CompaniesType  = "Companies"
	NotesType      = "Notes"
	PropertiesType = "Custom properties"
	ListsType      = "Static lists"
)

type hubspotClient struct {
	http  *http.Client
	base  string
	token string
}

func newHubSpotClient(ctx context.Context, token string) hubspotClient {
	svc := services.From(ctx)

	return hubspotClient{http: svc.HTTP, base: svc.HubSpotURL, token: token}
}

func (c hubspotClient) call(ctx context.Context, method, path string, body any, out any) error {
	var payload io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.base+path, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	switch {
	case res.StatusCode == http.StatusUnauthorized:
		return &ImportProblem{"HubSpot didn't accept the access token. Create a new one in the private app and import again."}
	case res.StatusCode == http.StatusForbidden:
		var reason struct{ Message string }
		json.NewDecoder(res.Body).Decode(&reason)
		return &ImportProblem{"The HubSpot private app is missing a scope. " + reason.Message}
	case res.StatusCode >= 300:
		return fmt.Errorf("HubSpot answered %s %s with %d", method, path, res.StatusCode)
	}

	return json.NewDecoder(res.Body).Decode(out)
}

func (c hubspotClient) get(ctx context.Context, path string, query url.Values, out any) error {
	if len(query) > 0 {
		path += "?" + query.Encode()
	}

	return c.call(ctx, http.MethodGet, path, nil, out)
}

type hubspotPaging struct {
	Paging *struct {
		Next struct {
			After string `json:"after"`
		} `json:"next"`
	} `json:"paging"`
}

func (p hubspotPaging) next() string {
	if p.Paging == nil {
		return ""
	}

	return p.Paging.Next.After
}

// HubSpotAccount checks the token and names the import after the HubSpot account.
func HubSpotAccount(ctx context.Context, token string) (string, error) {
	var account struct {
		PortalID int64 `json:"portalId"`
	}
	if err := newHubSpotClient(ctx, token).get(ctx, "/account-info/v3/details", nil, &account); err != nil {
		return "", err
	}

	return fmt.Sprintf("HubSpot account %d", account.PortalID), nil
}

func (run *importRun) hubspotStages() []string {
	parts := run.imp.Options.V.Parts
	stages := []string{}
	for _, part := range HubSpotParts {
		if slices.Contains(parts, part) {
			stages = append(stages, part)
		}
	}
	if slices.Contains(parts, "lists") {
		stages = append(stages, "members")
	}

	return stages
}

func (run *importRun) hubspotStep(ctx context.Context) (bool, error) {
	if run.imp.Credentials == nil {
		return false, &ImportProblem{"The HubSpot access token is gone. Start the import again."}
	}
	client := newHubSpotClient(ctx, run.imp.Credentials.Value)

	stages := run.hubspotStages()
	if run.cursor.Stage == "" {
		run.cursor.Stage = stages[0]
	}

	var more bool
	var err error
	switch run.cursor.Stage {
	case "owners":
		more, err = run.hubspotOwners(ctx, client)
	case "properties":
		err = run.hubspotProperties(ctx, client)
	case "companies":
		more, err = run.hubspotCompanies(ctx, client)
	case "contacts":
		more, err = run.hubspotContacts(ctx, client)
	case "notes":
		more, err = run.hubspotNotes(ctx, client)
	case "lists":
		more, err = run.hubspotLists(ctx, client)
	case "members":
		more, err = run.hubspotMembers(ctx, client)
	}
	if err != nil {
		return false, err
	}

	index := slices.Index(stages, run.cursor.Stage)
	run.imp.Progress = float64(index) / float64(len(stages))
	if more {
		return false, nil
	}
	if index == len(stages)-1 {
		return true, nil
	}
	run.cursor = models.ImportCursor{Stage: stages[index+1]}

	return false, nil
}

func (run *importRun) hubspotOwners(ctx context.Context, client hubspotClient) (bool, error) {
	var page struct {
		hubspotPaging
		Results []struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"results"`
	}
	query := url.Values{"limit": {"100"}}
	if run.cursor.After != "" {
		query.Set("after", run.cursor.After)
	}
	if err := client.get(ctx, "/crm/v3/owners", query, &page); err != nil {
		return false, err
	}

	owners := []models.ImportOwner{}
	if run.imp.Owners != nil {
		owners = run.imp.Owners.V
	}
	users, err := model.Query[models.User]().WhereEq("status", models.Active).Get(ctx)
	if err != nil {
		return false, err
	}
	for _, result := range page.Results {
		owner := models.ImportOwner{SourceID: result.ID, SourceEmail: result.Email}
		for _, user := range users {
			if strings.EqualFold(user.Email, result.Email) {
				owner.UserID = &user.ID
			}
		}
		owners = append(owners, owner)
	}
	run.imp.Owners = new(db.NewJSON(owners))
	run.cursor.After = page.next()

	return run.cursor.After != "", nil
}

// ownerFor maps a HubSpot owner to the Waystation user with the same email, and counts the record against that owner.
func (run *importRun) ownerFor(sourceID string) *int64 {
	if run.imp.Owners == nil || sourceID == "" {
		return nil
	}
	for i, owner := range run.imp.Owners.V {
		if owner.SourceID == sourceID {
			run.imp.Owners.V[i].Contacts++
			return owner.UserID
		}
	}

	return nil
}

type hubspotProperty struct {
	Name             string `json:"name"`
	Label            string `json:"label"`
	Type             string `json:"type"`
	FieldType        string `json:"fieldType"`
	HubspotDefined   bool   `json:"hubspotDefined"`
	Hidden           bool   `json:"hidden"`
	Calculated       bool   `json:"calculated"`
	ModificationMeta struct {
		ReadOnlyValue bool `json:"readOnlyValue"`
	} `json:"modificationMetadata"`
	Options []struct {
		Label string `json:"label"`
		Value string `json:"value"`
	} `json:"options"`
}

var reservedKeys = map[models.CustomFieldEntity][]string{
	models.ContactField: {"id", "name", "email", "job_title", "company", "reports_to", "owner", "lifecycle_stage", "source", "tags"},
	models.CompanyField: {"id", "name", "domain", "owner"},
}

var nonWord = regexp.MustCompile(`[^a-z0-9]+`)

// hubspotProperties turns the custom contact and company properties into custom fields, reusing fields with the same key.
func (run *importRun) hubspotProperties(ctx context.Context, client hubspotClient) error {
	imported := []models.ImportProperty{}
	for entity, object := range map[models.CustomFieldEntity]string{models.ContactField: "contacts", models.CompanyField: "companies"} {
		var page struct {
			Results []hubspotProperty `json:"results"`
		}
		if err := client.get(ctx, "/crm/v3/properties/"+object, nil, &page); err != nil {
			return err
		}

		for _, property := range page.Results {
			if property.HubspotDefined || property.Hidden || property.Calculated {
				continue
			}

			key := strings.Trim(nonWord.ReplaceAllString(strings.ToLower(property.Label), "_"), "_")
			if key == "" || slices.Contains(reservedKeys[entity], key) {
				key = "hubspot_" + nonWord.ReplaceAllString(property.Name, "_")
			}

			field := models.CustomField{Entity: entity, Key: key, Label: property.Label, Type: models.TextField}
			labels := map[string]string{}
			switch {
			case property.Type == "number":
				field.Type = models.NumberField
			case property.Type == "date" || property.Type == "datetime":
				field.Type = models.DateField
			case property.Type == "bool" || property.FieldType == "booleancheckbox":
				field.Type = models.BooleanField
			case property.Type == "enumeration" && property.FieldType != "checkbox" && len(property.Options) >= 2:
				field.Type = models.DropdownField
				options := []string{}
				for _, option := range property.Options {
					labels[option.Value] = option.Label
					options = append(options, option.Label)
				}
				field.Options = new(db.NewJSON(options))
			}

			existing, err := model.Query[models.CustomField]().WhereEq("entity", entity).WhereEq("key", key).First(ctx)
			switch {
			case err == nil:
				field = existing
				run.tally(PropertiesType).Updated++
			case db.IsNotFound(err):
				if err := model.Create(ctx, &field); err != nil {
					return err
				}
				run.tally(PropertiesType).Created++
			default:
				return err
			}
			if entity == models.ContactField {
				run.fields[field.Key] = field
			}

			imported = append(imported, models.ImportProperty{Entity: entity, Name: property.Name, Key: field.Key, Labels: labels})
		}
	}

	run.imp.Options.V.Properties = imported

	return nil
}

// customValues converts a HubSpot record's custom properties into custom field values. Values that don't fit are left out.
func (run *importRun) customValues(ctx context.Context, entity models.CustomFieldEntity, values map[string]string) (map[string]any, error) {
	fields, err := model.Query[models.CustomField]().WhereEq("entity", entity).Get(ctx)
	if err != nil {
		return nil, err
	}
	byKey := map[string]models.CustomField{}
	for _, field := range fields {
		byKey[field.Key] = field
	}

	converted := map[string]any{}
	for _, property := range run.imp.Options.V.Properties {
		text := strings.TrimSpace(values[property.Name])
		field, ok := byKey[property.Key]
		if property.Entity != entity || text == "" || !ok {
			continue
		}
		if label, ok := property.Labels[text]; ok {
			text = label
		}
		if value, problem := customValue(field, text); problem == "" {
			converted[property.Key] = value
		}
	}

	return converted, nil
}

func (run *importRun) propertyNames(entity models.CustomFieldEntity, standard ...string) string {
	for _, property := range run.imp.Options.V.Properties {
		if property.Entity == entity {
			standard = append(standard, property.Name)
		}
	}

	return strings.Join(standard, ",")
}

type hubspotObjects struct {
	hubspotPaging
	Results []struct {
		ID           string            `json:"id"`
		Properties   map[string]string `json:"properties"`
		Associations map[string]struct {
			Results []struct {
				ID string `json:"id"`
			} `json:"results"`
		} `json:"associations"`
	} `json:"results"`
}

func (run *importRun) objectPage(ctx context.Context, client hubspotClient, object string, query url.Values) (hubspotObjects, error) {
	var page hubspotObjects
	query.Set("limit", "100")
	if run.cursor.After != "" {
		query.Set("after", run.cursor.After)
	}
	err := client.get(ctx, "/crm/v3/objects/"+object, query, &page)
	run.cursor.After = page.next()

	return page, err
}

func (run *importRun) hubspotCompanies(ctx context.Context, client hubspotClient) (bool, error) {
	page, err := run.objectPage(ctx, client, "companies", url.Values{
		"properties": {run.propertyNames(models.CompanyField, "name", "domain", "hubspot_owner_id")},
	})
	if err != nil {
		return false, err
	}

	for _, result := range page.Results {
		name := strings.TrimSpace(result.Properties["name"])
		domain := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(result.Properties["domain"])), "www.")
		if name == "" {
			name = domain
		}
		if utf8.RuneCountInString(name) > maxText || utf8.RuneCountInString(domain) > maxText {
			detail := fmt.Sprintf("The name or domain is longer than %d characters.", maxText)
			if err := run.skip(ctx, skippedRecord{Kind: CompaniesType, Record: name, SourceID: result.ID, Reason: models.InvalidValue, Detail: detail}); err != nil {
				return false, err
			}
			continue
		}
		if name == "" {
			if err := run.skip(ctx, skippedRecord{Kind: CompaniesType, Record: "Company " + result.ID, SourceID: result.ID, Reason: models.InvalidValue, Detail: "The company has no name or domain."}); err != nil {
				return false, err
			}
			continue
		}

		custom, err := run.customValues(ctx, models.CompanyField, result.Properties)
		if err != nil {
			return false, err
		}
		if err := run.importCompany(ctx, result.ID, name, domain, run.ownerFor(result.Properties["hubspot_owner_id"]), custom); err != nil {
			return false, err
		}
	}

	return run.cursor.After != "", nil
}

// importCompany matches the company on its domain, or creates it. A second company with a domain this import already used is skipped and its contacts go to the first.
func (run *importRun) importCompany(ctx context.Context, sourceID, name, domain string, ownerID *int64, custom map[string]any) error {
	var company models.Company
	found := false
	if domain != "" {
		var err error
		company, err = model.Query[models.Company]().WhereEq("domain", domain).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		found = err == nil
	} else {
		// With no domain to match on, the only link is the record an earlier import made from the same HubSpot company.
		var err error
		company, err = model.Query[models.Company]().
			WhereIn("id", importedBefore(CompaniesType, sourceID)).
			WhereEq("normalized_name", strings.ToLower(name)).
			WhereNull("domain").
			First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		found = err == nil
	}

	if found {
		earlier, err := db.Table("import_records").
			WhereEq("import_id", run.imp.ID).
			WhereEq("type", CompaniesType).
			WhereEq("record_id", company.ID).
			Value[string](ctx, "source_id")
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if err := run.remember(ctx, CompaniesType, sourceID, company.ID, false); err != nil {
			return err
		}
		if earlier != "" {
			return run.skip(ctx, skippedRecord{
				Kind: CompaniesType, Record: name, SourceID: sourceID, Reason: models.DuplicateDomain,
				Detail: fmt.Sprintf("%s already belongs to %s, from %s company %s", domain, company.Name, run.imp.Source.Label(), earlier),
			})
		}

		if len(custom) > 0 {
			merged := company.CustomFields.V
			if merged == nil {
				merged = map[string]any{}
			}
			for key, value := range custom {
				merged[key] = value
			}
			if err := model.Update(ctx, &company, db.Values{"custom_fields": db.NewJSON(merged)}); err != nil {
				return err
			}
		}
		run.countUpdated(CompaniesType)

		return nil
	}

	if ownerID == nil {
		ownerID = &run.imp.User.ID
	}
	company = models.Company{Name: name, OwnerID: ownerID, CustomFields: db.NewJSON(custom)}
	if domain != "" {
		company.Domain = &domain
	}
	if err := model.Create(ctx, &company); err != nil {
		return err
	}
	run.countCreated(CompaniesType)

	return run.remember(ctx, CompaniesType, sourceID, company.ID, true)
}

func (run *importRun) hubspotContacts(ctx context.Context, client hubspotClient) (bool, error) {
	page, err := run.objectPage(ctx, client, "contacts", url.Values{
		"properties": {run.propertyNames(models.ContactField, "email", "firstname", "lastname", "jobtitle", "lifecyclestage", "hubspot_owner_id", "associatedcompanyid")},
	})
	if err != nil {
		return false, err
	}

	companyIDs := []string{}
	for _, result := range page.Results {
		if id := result.Properties["associatedcompanyid"]; id != "" {
			companyIDs = append(companyIDs, id)
		}
	}
	companies, err := run.lookup(ctx, CompaniesType, companyIDs)
	if err != nil {
		return false, err
	}

	for _, result := range page.Results {
		props := result.Properties
		rec := contactRecord{Email: props["email"], SourceID: result.ID}
		if name := strings.TrimSpace(props["firstname"] + " " + props["lastname"]); name != "" {
			rec.Name = &name
		}
		if title := strings.TrimSpace(props["jobtitle"]); title != "" {
			rec.JobTitle = &title
		}
		if stage, ok := parseStage(props["lifecyclestage"]); ok {
			rec.LifecycleStage = stage
		}
		if id, ok := companies[props["associatedcompanyid"]]; ok {
			rec.CompanyID = &id
		}
		rec.OwnerID = run.ownerFor(props["hubspot_owner_id"])
		if rec.CustomFields, err = run.customValues(ctx, models.ContactField, props); err != nil {
			return false, err
		}

		contact, err := run.importContact(ctx, rec)
		if err != nil {
			return false, err
		}
		if contact != nil {
			if err := run.remember(ctx, ContactsType, result.ID, contact.ID, false); err != nil {
				return false, err
			}
		}
	}

	return run.cursor.After != "", nil
}

var tags = regexp.MustCompile(`<[^>]*>`)

func (run *importRun) hubspotNotes(ctx context.Context, client hubspotClient) (bool, error) {
	page, err := run.objectPage(ctx, client, "notes", url.Values{
		"properties":   {"hs_note_body,hs_timestamp,hubspot_owner_id"},
		"associations": {"contacts"},
	})
	if err != nil {
		return false, err
	}

	contactIDs := []string{}
	for _, result := range page.Results {
		for _, contact := range result.Associations["contacts"].Results {
			contactIDs = append(contactIDs, contact.ID)
		}
	}
	contacts, err := run.lookup(ctx, ContactsType, contactIDs)
	if err != nil {
		return false, err
	}

	for _, result := range page.Results {
		var contactID int64
		for _, contact := range result.Associations["contacts"].Results {
			if id, ok := contacts[contact.ID]; ok {
				contactID = id
				break
			}
		}
		text := strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(strings.ReplaceAll(result.Properties["hs_note_body"], "<br>", "\n"), "")))
		if contactID == 0 || text == "" {
			continue
		}

		at := date.Now(ctx)
		if parsed, err := time.Parse(time.RFC3339, result.Properties["hs_timestamp"]); err == nil {
			at = parsed
		}
		userID := run.ownerFor(result.Properties["hubspot_owner_id"])
		if userID == nil {
			userID = &run.imp.User.ID
		}
		known, err := db.Table("notes").WhereEq("contact_id", contactID).WhereIn("id", importedBefore(NotesType, result.ID)).Exists(ctx)
		if err != nil {
			return false, err
		}
		if known {
			continue
		}
		noteID, err := db.Table("notes").InsertGetID(ctx, db.Values{
			"contact_id": contactID, "user_id": userID, "body": text, "created_at": at, "updated_at": at,
		})
		if err != nil {
			return false, err
		}
		if err := run.remember(ctx, NotesType, result.ID, noteID, true); err != nil {
			return false, err
		}
		run.tally(NotesType).Created++
	}

	return run.cursor.After != "", nil
}

func (run *importRun) hubspotLists(ctx context.Context, client hubspotClient) (bool, error) {
	var page struct {
		Lists []struct {
			ListID string `json:"listId"`
			Name   string `json:"name"`
		} `json:"lists"`
		HasMore bool `json:"hasMore"`
		Offset  int  `json:"offset"`
	}
	body := map[string]any{"processingTypes": []string{"MANUAL", "SNAPSHOT"}, "objectTypeId": "0-1", "count": 100, "offset": run.cursor.Row}
	if err := client.call(ctx, http.MethodPost, "/crm/v3/lists/search", body, &page); err != nil {
		return false, err
	}

	for _, list := range page.Lists {
		if _, err := run.importList(ctx, list.ListID, list.Name); err != nil {
			return false, err
		}
	}
	run.cursor.Row = page.Offset

	return page.HasMore, nil
}

// importList finds the static list with this name, or creates it.
func (run *importRun) importList(ctx context.Context, sourceID, name string) (int64, error) {
	list, err := model.Query[models.List]().WhereEq("kind", models.StaticList).WhereEq("name", name).First(ctx)
	switch {
	case err == nil:
		run.tally(ListsType).Updated++
	case db.IsNotFound(err):
		list = models.List{Name: name, Kind: models.StaticList, OwnerID: run.imp.User.ID}
		if err := model.Create(ctx, &list); err != nil {
			return 0, err
		}
		run.tally(ListsType).Created++
	default:
		return 0, err
	}

	return list.ID, run.remember(ctx, ListsType, sourceID, list.ID, false)
}

// hubspotMembers adds one page of one list's members. The cursor's row is which of the imported lists it's on.
func (run *importRun) hubspotMembers(ctx context.Context, client hubspotClient) (bool, error) {
	type record struct {
		SourceID string `db:"source_id"`
		RecordID int64  `db:"record_id"`
	}
	lists, err := db.Table("import_records").
		Select("source_id", "record_id").
		WhereEq("import_id", run.imp.ID).
		WhereEq("type", ListsType).
		OrderBy("id").
		Get[record](ctx)
	if err != nil {
		return false, err
	}
	if run.cursor.Row >= len(lists) {
		return false, nil
	}
	list := lists[run.cursor.Row]

	var page struct {
		hubspotPaging
		Results []struct {
			RecordID string `json:"recordId"`
		} `json:"results"`
	}
	query := url.Values{"limit": {"250"}}
	if run.cursor.After != "" {
		query.Set("after", run.cursor.After)
	}
	if err := client.get(ctx, "/crm/v3/lists/"+url.PathEscape(list.SourceID)+"/memberships", query, &page); err != nil {
		return false, err
	}

	sourceIDs := []string{}
	for _, result := range page.Results {
		sourceIDs = append(sourceIDs, result.RecordID)
	}
	if err := run.addMembers(ctx, list.RecordID, sourceIDs); err != nil {
		return false, err
	}

	run.cursor.After = page.next()
	if run.cursor.After == "" {
		run.cursor.Row++
	}

	return run.cursor.Row < len(lists), nil
}

// addMembers puts the contacts this import made from these source IDs on the list.
func (run *importRun) addMembers(ctx context.Context, listID int64, sourceIDs []string) error {
	contacts, err := run.lookup(ctx, ContactsType, sourceIDs)
	if err != nil || len(contacts) == 0 {
		return err
	}
	ids := make([]int64, 0, len(contacts))
	for _, id := range contacts {
		ids = append(ids, id)
	}

	members := db.Table("list_members").Select("contact_id").WhereEq("list_id", listID)
	joining := db.Table("contacts").WhereIn("id", ids).WhereNotIn("id", members)

	return addMembers(ctx, listID, joining, ViaImport, &run.imp.User.ID, date.Now(ctx))
}

func (run *importRun) remember(ctx context.Context, kind, sourceID string, recordID int64, created bool) error {
	_, err := db.Table("import_records").InsertOrIgnore(ctx, db.Values{
		"import_id": run.imp.ID, "type": kind, "source_id": sourceID, "record_id": recordID, "created": created,
	})

	return err
}

// importedBefore selects the records any HubSpot import made from the source record.
func importedBefore(kind, sourceID string) *db.Query {
	return db.Table("import_records").Select("record_id").
		WhereIn("import_id", db.Table("imports").Select("id").WhereEq("source", models.HubSpotImport)).
		WhereEq("type", kind).
		WhereEq("source_id", sourceID)
}

// lookup maps source IDs to the records this import made from them.
func (run *importRun) lookup(ctx context.Context, kind string, sourceIDs []string) (map[string]int64, error) {
	found := map[string]int64{}
	if len(sourceIDs) == 0 {
		return found, nil
	}

	type record struct {
		SourceID string `db:"source_id"`
		RecordID int64  `db:"record_id"`
	}
	rows, err := db.Table("import_records").
		Select("source_id", "record_id").
		WhereEq("import_id", run.imp.ID).
		WhereEq("type", kind).
		WhereIn("source_id", sourceIDs).
		Get[record](ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		found[row.SourceID] = row.RecordID
	}

	return found, nil
}
