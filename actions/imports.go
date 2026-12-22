package actions

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	lmail "go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/urls"

	"app/models"
)

const (
	importStepRows = 1000
	ContactsType   = "Contacts"
)

// errImportStopped rolls back a step when the import was canceled while it ran.
var errImportStopped = errors.New("import stopped")

// ImportProblem is a reason the whole import can't go on, worded for the person who started it.
type ImportProblem struct{ Message string }

func (e *ImportProblem) Error() string { return e.Message }

// ImportStep runs the next chunk of an import, then queues the step after it. Each step commits with its cursor, so a retried step starts where the last one left off.
type ImportStep struct {
	ImportID int64
	Revision int
}

const ImportStallInterval = 15 * time.Minute

func RecoverImports(ctx context.Context) error {
	now := date.Now(ctx)
	cutoff := now.Add(-ImportStallInterval)
	stalled := func() *db.Query {
		return db.Table("imports").WhereEq("status", models.ImportRunning).
			Where("updated_at", "<=", cutoff).
			WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereNull("recovery_at").OrWhere("recovery_at", "<=", cutoff)
			})
	}
	type checkpoint struct {
		ID       int64 `db:"id"`
		Revision int   `db:"revision"`
	}
	steps, err := stalled().Select("id", "revision").OrderBy("updated_at").OrderBy("id").Limit(100).Get[checkpoint](ctx)
	if err != nil {
		return err
	}
	var errs []error
	for _, step := range steps {
		claimed, err := stalled().WhereEq("id", step.ID).WhereEq("revision", step.Revision).
			Update(ctx, db.Values{"recovery_at": now})
		if err != nil {
			return err
		}
		if claimed != 0 {
			if _, err := queue.Dispatch(ctx, ImportStep{ImportID: step.ID, Revision: step.Revision}); err != nil {
				errs = append(errs, fmt.Errorf("recover import %d: %w", step.ID, err))
			}
		}
	}

	return errors.Join(errs...)
}

func (ImportStep) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{time.Minute, 5 * time.Minute}, Timeout: 5 * time.Minute}
}

func (j ImportStep) Handle(ctx context.Context) error {
	imp, err := model.Query[models.Import]().With("user").Find(ctx, j.ImportID)
	if err != nil {
		return err
	}
	if imp.Status != models.ImportRunning || imp.Revision != j.Revision {
		return nil
	}

	var done bool
	err = db.Transaction(ctx, func(ctx context.Context) error {
		run, err := newImportRun(ctx, &imp)
		if err != nil {
			return err
		}

		switch imp.Source {
		case models.CSVImport:
			done, err = run.csvStep(ctx)
		case models.HubSpotImport:
			done, err = run.hubspotStep(ctx)
		case models.SendyImport:
			done, err = run.sendyStep(ctx)
		}
		if err != nil {
			return err
		}
		if err := run.addToList(ctx); err != nil {
			return err
		}

		if err := run.save(ctx); err != nil {
			return err
		}
		if done {
			return finishImport(ctx, imp.ID)
		}
		_, err = queue.Dispatch(ctx, ImportStep{ImportID: imp.ID, Revision: j.Revision + 1})
		return err
	})
	if errors.Is(err, errImportStopped) {
		return nil
	}
	if problem, ok := errors.AsType[*ImportProblem](err); ok {
		return j.fail(ctx, problem.Message)
	}

	return err
}

func (j ImportStep) Failed(ctx context.Context, err error) error {
	if db.FailureOf(err) == db.ConnectionFailure {
		return j.fail(ctx, "Waystation lost its connection to the database it was importing from. Check that it's running, then start the import again.")
	}

	return j.fail(ctx, "The import stopped on an error: "+err.Error())
}

// CancelImport stops a running import. Records from steps that already ran stay.
func CancelImport(ctx context.Context, imp *models.Import) (bool, error) {
	stopped, err := model.Query[models.Import]().
		WhereEq("id", imp.ID).
		WhereEq("status", models.ImportRunning).
		Update(ctx, db.Values{"status": models.ImportCanceled, "finished_at": date.Now(ctx), "credentials": nil})
	if err != nil || stopped == 0 {
		return false, err
	}

	return true, removeImportFile(ctx, imp)
}

func (j ImportStep) fail(ctx context.Context, message string) error {
	imp, err := model.Find[models.Import](ctx, j.ImportID)
	if err != nil {
		return err
	}

	changed, err := model.Query[models.Import]().
		WhereEq("id", j.ImportID).
		WhereEq("revision", j.Revision).
		WhereEq("status", models.ImportRunning).
		Update(ctx, db.Values{"status": models.ImportFailed, "error": message, "finished_at": date.Now(ctx), "credentials": nil})
	if err != nil || changed == 0 {
		return err
	}
	if imp.UserID != nil {
		if err := Notify(ctx, *imp.UserID, models.ImportNotice, fmt.Sprintf("Your %s import stopped", imp.Source.Label()), message, fmt.Sprintf("/settings/imports/%d", imp.ID)); err != nil {
			return err
		}
	}

	return removeImportFile(ctx, &imp)
}

func finishImport(ctx context.Context, id int64) error {
	imp, err := model.Query[models.Import]().With("user").Find(ctx, id)
	if err != nil {
		return err
	}

	status := models.ImportCompleted
	if imp.Skipped > 0 {
		status = models.ImportCompletedSkipping
	}
	err = model.Update(ctx, &imp, db.Values{"status": status, "progress": 1, "finished_at": date.Now(ctx), "credentials": nil})
	if err != nil {
		return err
	}
	if err := db.AfterCommit(ctx, func(ctx context.Context) error {
		return removeImportFile(ctx, &imp)
	}); err != nil {
		return err
	}
	if imp.User == nil {
		return nil
	}

	detail := fmt.Sprintf("%s created, %s updated, %s skipped", GroupDigits(imp.Created), GroupDigits(imp.Updated), GroupDigits(imp.Skipped))
	if err := Notify(ctx, imp.User.ID, models.ImportNotice, fmt.Sprintf("Your %s import finished", imp.Source.Label()), detail, fmt.Sprintf("/settings/imports/%d", imp.ID)); err != nil {
		return err
	}

	message := lmail.Message{
		Subject: fmt.Sprintf("Your %s import finished", imp.Source.Label()),
		View:    "mails.import-finished",
		Data: map[string]any{
			"source":  imp.Source.Label(),
			"name":    imp.Name,
			"created": GroupDigits(imp.Created),
			"updated": GroupDigits(imp.Updated),
			"skipped": GroupDigits(imp.Skipped),
			"url":     urls.To(ctx, fmt.Sprintf("/settings/imports/%d", imp.ID)),
		},
	}

	return lmail.To(lmail.Addr(imp.User.Email, imp.User.Name)).Queue(ctx, message)
}

func removeImportFile(ctx context.Context, imp *models.Import) error {
	if imp.FilePath == nil {
		return nil
	}
	if err := storage.Delete(ctx, *imp.FilePath); err != nil {
		return err
	}

	_, err := model.Query[models.Import]().WhereEq("id", imp.ID).Update(ctx, db.Values{"file_path": nil})

	return err
}

// importRun holds what one step needs while it saves records.
type importRun struct {
	imp        *models.Import
	cursor     models.ImportCursor
	fields     map[string]models.CustomField
	companies  map[string]int64
	contactIDs []int64
}

func newImportRun(ctx context.Context, imp *models.Import) (*importRun, error) {
	if imp.User == nil {
		return nil, &ImportProblem{"The person who started this import no longer has an account."}
	}

	fields, err := model.Query[models.CustomField]().WhereEq("entity", models.ContactField).Get(ctx)
	if err != nil {
		return nil, err
	}

	run := &importRun{imp: imp, fields: map[string]models.CustomField{}, companies: map[string]int64{}}
	for _, field := range fields {
		run.fields[field.Key] = field
	}
	if imp.Cursor != nil {
		run.cursor = imp.Cursor.V
	}

	return run, nil
}

func (run *importRun) save(ctx context.Context) error {
	imp := run.imp
	saved, err := model.Query[models.Import]().
		WhereEq("id", imp.ID).
		WhereEq("revision", imp.Revision).
		WhereEq("status", models.ImportRunning).
		Update(ctx, db.Values{
			"revision":    imp.Revision + 1,
			"recovery_at": nil,
			"updated_at":  date.Now(ctx),
			"cursor":      db.NewJSON(run.cursor),
			"options":     imp.Options,
			"progress":    imp.Progress,
			"created":     imp.Created,
			"updated":     imp.Updated,
			"skipped":     imp.Skipped,
			"suppressed":  imp.Suppressed,
			"breakdown":   imp.Breakdown,
			"owners":      imp.Owners,
		})
	if err != nil {
		return err
	}
	if saved == 0 {
		return errImportStopped
	}

	return nil
}

func (run *importRun) tally(kind string) *models.ImportTally {
	for i := range run.imp.Breakdown.V {
		if run.imp.Breakdown.V[i].Type == kind {
			return &run.imp.Breakdown.V[i]
		}
	}
	run.imp.Breakdown.V = append(run.imp.Breakdown.V, models.ImportTally{Type: kind})

	return &run.imp.Breakdown.V[len(run.imp.Breakdown.V)-1]
}

func (run *importRun) countCreated(kind string) {
	run.tally(kind).Created++
	run.imp.Created++
}

func (run *importRun) countUpdated(kind string) {
	run.tally(kind).Updated++
	run.imp.Updated++
}

type skippedRecord struct {
	Kind     string
	Record   string
	SourceID string
	Reason   models.SkipReason
	Detail   string
	Row      []string
}

func (run *importRun) skip(ctx context.Context, s skippedRecord) error {
	run.tally(s.Kind).Skipped++
	run.imp.Skipped++

	skip := models.ImportSkip{
		ImportID:  run.imp.ID,
		Record:    truncate(s.Record, 255),
		Type:      strings.TrimSuffix(s.Kind, "s"),
		Reason:    s.Reason,
		CreatedAt: date.Now(ctx),
	}
	if s.SourceID != "" {
		skip.SourceID = &s.SourceID
	}
	if s.Detail != "" {
		skip.Detail = &s.Detail
	}
	if s.Row != nil {
		skip.Row = new(db.NewJSON(s.Row))
	}

	return model.Create(ctx, &skip)
}

// contactRecord is one contact from any import source. Nil and empty fields leave an existing contact's value alone.
type contactRecord struct {
	Email          string
	Name           *string
	JobTitle       *string
	Source         *string
	CompanyName    string
	CompanyID      *int64
	OwnerID        *int64
	LifecycleStage models.LifecycleStage
	Tags           []string
	CustomFields   map[string]any
	SourceID       string
	Label          string
	Row            []string
}

func (rec contactRecord) skipped(reason models.SkipReason, detail string) skippedRecord {
	label := rec.Label
	if label == "" && rec.Name != nil {
		label = *rec.Name
	}
	if label == "" {
		label = rec.Email
	}

	return skippedRecord{Kind: ContactsType, Record: label, SourceID: rec.SourceID, Reason: reason, Detail: detail, Row: rec.Row}
}

// The longest text a contact's or company's own columns hold, and the longest tag.
const (
	maxText = 255
	maxTag  = 100
)

func (rec contactRecord) tooLong() string {
	values := []struct {
		label string
		text  *string
	}{{"email", &rec.Email}, {"name", rec.Name}, {"job title", rec.JobTitle}, {"source", rec.Source}, {"company name", &rec.CompanyName}}
	for _, value := range values {
		if value.text != nil && utf8.RuneCountInString(*value.text) > maxText {
			return fmt.Sprintf("The %s is longer than %d characters.", value.label, maxText)
		}
	}
	for _, tag := range rec.Tags {
		if utf8.RuneCountInString(tag) > maxTag {
			return fmt.Sprintf("The tag %q is longer than %d characters.", truncate(tag, 30)+"...", maxTag)
		}
	}

	return ""
}

// importContact creates the contact, or updates the one with the same normalized email.
func (run *importRun) importContact(ctx context.Context, rec contactRecord) (*models.Contact, error) {
	run.tally(ContactsType)
	email := models.NormalizeEmail(rec.Email)
	if email == "" {
		return nil, run.skip(ctx, rec.skipped(models.NoEmail, ""))
	}
	if !validEmail(email) {
		return nil, run.skip(ctx, rec.skipped(models.InvalidEmail, rec.Email))
	}
	if problem := rec.tooLong(); problem != "" {
		return nil, run.skip(ctx, rec.skipped(models.InvalidValue, problem))
	}

	contact, err := model.Query[models.Contact]().With("tags").WhereEq("normalized_email", email).First(ctx)
	isNew := db.IsNotFound(err)
	if err != nil && !isNew {
		return nil, err
	}
	if !isNew && !run.imp.Options.V.UpdateExisting {
		return nil, run.skip(ctx, rec.skipped(models.AlreadyExists, email))
	}

	if rec.CompanyID == nil && rec.CompanyName != "" {
		id, err := run.companyNamed(ctx, rec.CompanyName)
		if err != nil {
			return nil, err
		}
		rec.CompanyID = &id
	}
	if isNew {
		return run.createContact(ctx, email, rec)
	}

	return &contact, run.updateContact(ctx, &contact, rec)
}

func (run *importRun) createContact(ctx context.Context, email string, rec contactRecord) (*models.Contact, error) {
	user := run.imp.User
	companyID := rec.CompanyID
	if companyID == nil {
		matched, err := companyForEmail(ctx, email)
		if err != nil {
			return nil, err
		}
		companyID = matched
	}

	ownerID := rec.OwnerID
	if ownerID == nil {
		ownerID = &user.ID
	}
	stage := rec.LifecycleStage
	if stage == "" {
		stage = models.Subscriber
	}
	source := rec.Source
	if source == nil {
		source = new(run.imp.Source.Label() + " import")
	}
	customFields := rec.CustomFields
	if customFields == nil {
		customFields = map[string]any{}
	}

	now := date.Now(ctx)
	contact := models.Contact{
		Email:           strings.TrimSpace(rec.Email),
		NormalizedEmail: email,
		Name:            rec.Name,
		JobTitle:        rec.JobTitle,
		CompanyID:       companyID,
		OwnerID:         ownerID,
		LifecycleStage:  stage,
		Source:          source,
		CustomFields:    db.NewJSON(customFields),
		LastActivity:    new("Contact imported"),
		LastActivityAt:  &now,
	}
	if err := model.Create(ctx, &contact); err != nil {
		return nil, err
	}
	if err := RecordLifecycleChange(ctx, &contact, nil, user); err != nil {
		return nil, err
	}
	if err := SyncTags(ctx, &contact, rec.Tags); err != nil {
		return nil, err
	}

	run.countCreated(ContactsType)
	run.contactIDs = append(run.contactIDs, contact.ID)

	return &contact, nil
}

func (run *importRun) updateContact(ctx context.Context, contact *models.Contact, rec contactRecord) error {
	changes := db.Values{}
	if rec.Name != nil {
		changes["name"] = rec.Name
	}
	if rec.JobTitle != nil {
		changes["job_title"] = rec.JobTitle
	}
	if rec.Source != nil {
		changes["source"] = rec.Source
	}
	if rec.OwnerID != nil {
		changes["owner_id"] = rec.OwnerID
	}
	if rec.CompanyID != nil && !sameID(rec.CompanyID, contact.CompanyID) {
		changes["company_id"] = rec.CompanyID
		changes["reports_to_id"] = nil
	}
	if rec.LifecycleStage != "" {
		changes["lifecycle_stage"] = rec.LifecycleStage
	}
	if len(rec.CustomFields) > 0 {
		merged := maps.Clone(contact.CustomFields.V)
		if merged == nil {
			merged = map[string]any{}
		}
		maps.Copy(merged, rec.CustomFields)
		changes["custom_fields"] = db.NewJSON(merged)
	}

	previousStage, previousOwner := contact.LifecycleStage, contact.OwnerID
	if len(changes) > 0 {
		if err := model.Update(ctx, contact, changes); err != nil {
			return err
		}
	}
	if contact.OwnerID != nil && !sameID(previousOwner, contact.OwnerID) {
		if err := handOver(ctx, []int64{contact.ID}, *contact.OwnerID); err != nil {
			return err
		}
	}
	if contact.LifecycleStage != previousStage {
		if err := RecordLifecycleChange(ctx, contact, &previousStage, run.imp.User); err != nil {
			return err
		}
	}
	if _, moved := changes["company_id"]; moved {
		if err := UnlinkReports(ctx, contact); err != nil {
			return err
		}
	}

	if len(rec.Tags) > 0 {
		names := []string{}
		for _, tag := range contact.Tags {
			names = append(names, tag.Name)
		}
		if err := SyncTags(ctx, contact, append(names, rec.Tags...)); err != nil {
			return err
		}
	}

	run.countUpdated(ContactsType)
	run.contactIDs = append(run.contactIDs, contact.ID)

	return nil
}

// companyNamed finds the company by name, ignoring case, or creates it.
func (run *importRun) companyNamed(ctx context.Context, name string) (int64, error) {
	key := strings.ToLower(name)
	if id, ok := run.companies[key]; ok {
		return id, nil
	}

	company, err := model.Query[models.Company]().WhereEq("normalized_name", key).OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		company = models.Company{Name: name, OwnerID: &run.imp.User.ID, CustomFields: db.NewJSON(map[string]any{})}
		err = model.Create(ctx, &company)
		if err == nil {
			run.countCreated("Companies")
		}
	}
	if err != nil {
		return 0, err
	}
	run.companies[key] = company.ID

	return company.ID, nil
}

// addToList puts this step's contacts on the list the import was started with.
func (run *importRun) addToList(ctx context.Context) error {
	listID := run.imp.Options.V.ListID
	if listID == nil || len(run.contactIDs) == 0 {
		return nil
	}

	members := db.Table("list_members").Select("contact_id").WhereEq("list_id", *listID)
	joining := db.Table("contacts").WhereIn("id", run.contactIDs).WhereNotIn("id", members)

	return addMembers(ctx, *listID, joining, ViaImport, &run.imp.User.ID, date.Now(ctx))
}

// parseNumber reads a number people typed. NaN and infinity can't be stored, so they aren't numbers here.
func parseNumber(text string) (float64, bool) {
	number, err := strconv.ParseFloat(strings.ReplaceAll(text, ",", ""), 64)

	return number, err == nil && !math.IsNaN(number) && !math.IsInf(number, 0)
}

// customValue turns imported text into the field's type, or explains why it doesn't fit.
func customValue(field models.CustomField, text string) (any, string) {
	switch field.Type {
	case models.NumberField:
		number, ok := parseNumber(text)
		if !ok {
			return nil, fmt.Sprintf("%s must be a number, got %q.", field.Label, text)
		}
		return number, ""
	case models.BooleanField:
		switch strings.ToLower(text) {
		case "true", "yes", "y", "1":
			return true, ""
		case "false", "no", "n", "0":
			return false, ""
		}
		return nil, fmt.Sprintf("%s must be yes or no, got %q.", field.Label, text)
	case models.DateField:
		for _, layout := range []string{time.DateOnly, "01/02/2006", time.RFC3339} {
			if at, err := time.Parse(layout, text); err == nil {
				return at.Format(time.DateOnly), ""
			}
		}
		if millis, err := strconv.ParseInt(text, 10, 64); err == nil {
			return time.UnixMilli(millis).UTC().Format(time.DateOnly), ""
		}
		return nil, fmt.Sprintf("%s must be a date like 2026-12-31, got %q.", field.Label, text)
	case models.DropdownField:
		if field.Options != nil {
			for _, option := range field.Options.V {
				if strings.EqualFold(option, text) {
					return option, ""
				}
			}
		}
		return nil, fmt.Sprintf("%s has no option %q.", field.Label, text)
	}

	return text, ""
}

var stageAliases = map[string]models.LifecycleStage{
	"marketingqualifiedlead": models.MQL,
	"salesqualifiedlead":     models.SQL,
}

// parseStage accepts a stage's value or label, or HubSpot's internal names.
func parseStage(text string) (models.LifecycleStage, bool) {
	key := strings.ToLower(strings.ReplaceAll(text, " ", ""))
	if stage, ok := stageAliases[key]; ok {
		return stage, true
	}
	for _, stage := range models.LifecycleStages {
		if key == string(stage) || key == strings.ToLower(stage.Label()) {
			return stage, true
		}
	}

	return "", false
}

func splitTags(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' })
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)

	return err == nil && address.Address == email && strings.Contains(email[strings.LastIndex(email, "@"):], ".")
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit])
}

func GroupDigits(n int) string {
	text := strconv.Itoa(n)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}

	return text
}

// StartImport saves the import and queues its first step.
func StartImport(ctx context.Context, imp *models.Import) error {
	imp.Status = models.ImportRunning
	imp.StartedAt = date.Now(ctx)
	imp.Breakdown = db.NewJSON([]models.ImportTally{})

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, imp); err != nil {
			return err
		}
		_, err := queue.Dispatch(ctx, ImportStep{ImportID: imp.ID})

		return err
	})
}

// ImportList finds the static list an import adds contacts to, or creates one with the new name.
func ImportList(ctx context.Context, listID *int64, newList string, user *models.User) (*int64, error) {
	if newList != "" {
		list := models.List{Name: newList, Kind: models.StaticList, OwnerID: user.ID}
		if err := model.Create(ctx, &list); err != nil {
			return nil, err
		}
		return &list.ID, nil
	}
	if listID == nil {
		return nil, nil
	}

	list, err := model.Find[models.List](ctx, *listID)
	if db.IsNotFound(err) || (err == nil && list.Kind != models.StaticList) {
		return nil, Invalid("list_id", "Pick a static list.")
	}
	if err != nil {
		return nil, err
	}

	return &list.ID, nil
}
