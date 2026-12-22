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
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewContact struct {
	Email          string                       `json:"email" transform:"lowercase"`
	Name           *string                      `json:"name"`
	JobTitle       *string                      `json:"job_title"`
	CompanyID      *int64                       `json:"company_id"`
	ReportsToID    *int64                       `json:"reports_to_id"`
	OwnerID        validation.Sometimes[*int64] `json:"owner_id"`
	LifecycleStage models.LifecycleStage        `json:"lifecycle_stage"`
	Source         *string                      `json:"source"`
	Tags           []string                     `json:"tags"`
	CustomFields   map[string]any               `json:"custom_fields"`
}

func (f *NewContact) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.Contact]("normalized_email")),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.JobTitle, rule.Max(255)),
		rule.Field(&f.CompanyID, model.Exists[models.Company]()),
		rule.Field(&f.ReportsToID, model.Exists[models.Contact]()),
		rule.Field(&f.OwnerID, model.Exists[models.User]()),
		rule.Field(&f.LifecycleStage, rule.In(models.LifecycleStages...)),
		rule.Field(&f.Source, rule.Max(255)),
		rule.Field(&f.Tags, rule.Max(50), rule.Each(rule.Max(100))),
	)
}

type ContactChanges struct {
	Email          validation.Sometimes[string]                `json:"email" transform:"lowercase"`
	Name           validation.Sometimes[*string]               `json:"name"`
	JobTitle       validation.Sometimes[*string]               `json:"job_title"`
	CompanyID      validation.Sometimes[*int64]                `json:"company_id"`
	ReportsToID    validation.Sometimes[*int64]                `json:"reports_to_id"`
	OwnerID        validation.Sometimes[*int64]                `json:"owner_id"`
	LifecycleStage validation.Sometimes[models.LifecycleStage] `json:"lifecycle_stage"`
	Source         validation.Sometimes[*string]               `json:"source"`
	Tags           validation.Sometimes[[]string]              `json:"tags"`
	CustomFields   map[string]any                              `json:"custom_fields"`
}

func (f *ContactChanges) Rules(r *web.Request) (validation.Rules, error) {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.Contact]("normalized_email").Ignore(contact)),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.JobTitle, rule.Max(255)),
		rule.Field(&f.CompanyID, model.Exists[models.Company]()),
		rule.Field(&f.ReportsToID, model.Exists[models.Contact]()),
		rule.Field(&f.OwnerID, model.Exists[models.User]()),
		rule.Field(&f.LifecycleStage, rule.Required, rule.In(models.LifecycleStages...)),
		rule.Field(&f.Source, rule.Max(255)),
		rule.Field(&f.Tags, rule.Max(50), rule.Each(rule.Max(100))),
	), nil
}

// CreateContact saves a validated contact. The current user owns it unless the form names an owner.
func CreateContact(r *web.Request, form NewContact) (models.Contact, error) {
	user := models.CurrentUser(r)

	ownerID := &user.ID
	if form.OwnerID.Present {
		ownerID = form.OwnerID.Value
	}
	if err := CheckActiveUser(r, "owner_id", ownerID, &user.ID); err != nil {
		return models.Contact{}, err
	}

	companyID := form.CompanyID
	if companyID == nil {
		matched, err := companyForEmail(r, form.Email)
		if err != nil {
			return models.Contact{}, err
		}
		companyID = matched
	}

	if err := checkReportsTo(r, form.ReportsToID, companyID, 0); err != nil {
		return models.Contact{}, err
	}

	customFields, err := mergeCustomFields(r, models.ContactField, nil, form.CustomFields)
	if err != nil {
		return models.Contact{}, err
	}

	now := date.Now(r)
	contact := models.Contact{
		Email:           form.Email,
		NormalizedEmail: models.NormalizeEmail(form.Email),
		Name:            form.Name,
		JobTitle:        form.JobTitle,
		CompanyID:       companyID,
		ReportsToID:     form.ReportsToID,
		OwnerID:         ownerID,
		LifecycleStage:  form.LifecycleStage,
		Source:          form.Source,
		CustomFields:    db.NewJSON(customFields),
		LastActivity:    new("Contact created"),
		LastActivityAt:  &now,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &contact); err != nil {
			return err
		}
		if err := RecordLifecycleChange(ctx, &contact, nil, user); err != nil {
			return err
		}

		return SyncTags(ctx, &contact, form.Tags)
	})
	if err != nil {
		return models.Contact{}, failContactSave(err)
	}

	return contact, nil
}

// UpdateContact applies the fields the form sent. Moving to another company clears the reporting lines.
func UpdateContact(r *web.Request, contact *models.Contact, form ContactChanges) error {
	changes := db.Values{
		"name":            form.Name,
		"job_title":       form.JobTitle,
		"company_id":      form.CompanyID,
		"reports_to_id":   form.ReportsToID,
		"owner_id":        form.OwnerID,
		"lifecycle_stage": form.LifecycleStage,
		"source":          form.Source,
	}

	if email, sent := form.Email.Get(); sent {
		changes["email"] = email
		changes["normalized_email"] = models.NormalizeEmail(email)
	}

	if ownerID, sent := form.OwnerID.Get(); sent {
		if err := CheckActiveUser(r, "owner_id", ownerID, contact.OwnerID); err != nil {
			return err
		}
	}

	companyID, companySent := form.CompanyID.Get()
	movedCompany := companySent && !sameID(companyID, contact.CompanyID)
	if !companySent {
		companyID = contact.CompanyID
	}

	reportsToID, reportsToSent := form.ReportsToID.Get()
	if movedCompany && !reportsToSent {
		changes["reports_to_id"] = nil
	}
	if reportsToSent {
		if err := checkReportsTo(r, reportsToID, companyID, contact.ID); err != nil {
			return err
		}
	}

	if form.CustomFields != nil {
		customFields, err := mergeCustomFields(r, models.ContactField, contact.CustomFields.V, form.CustomFields)
		if err != nil {
			return err
		}
		changes["custom_fields"] = db.NewJSON(customFields)
	}

	previousStage := contact.LifecycleStage
	previousOwner := contact.OwnerID

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, contact, changes); err != nil {
			return err
		}
		if contact.OwnerID != nil && !sameID(previousOwner, contact.OwnerID) {
			if err := handOver(ctx, []int64{contact.ID}, *contact.OwnerID); err != nil {
				return err
			}
		}

		if contact.LifecycleStage != previousStage {
			if err := RecordLifecycleChange(ctx, contact, &previousStage, models.CurrentUser(r)); err != nil {
				return err
			}
		}

		if movedCompany {
			if err := UnlinkReports(ctx, contact); err != nil {
				return err
			}
		}

		if tags, sent := form.Tags.Get(); sent {
			return SyncTags(ctx, contact, tags)
		}

		return nil
	})

	return failContactSave(err)
}

func AddNote(ctx context.Context, contact *models.Contact, user *models.User, body string) (models.Note, error) {
	note := models.Note{ContactID: contact.ID, UserID: &user.ID, Body: body}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &note); err != nil {
			return err
		}

		return TouchActivity(ctx, contact.ID, "Note added by "+user.Name, note.CreatedAt)
	})

	return note, err
}

// SyncTags gives the contact exactly these tags, creating any that don't exist. Names match case-insensitively.
func SyncTags(ctx context.Context, contact *models.Contact, names []string) error {
	tags := []models.Tag{}
	seen := map[string]bool{}

	for _, name := range names {
		name = strings.TrimSpace(name)
		key := strings.ToLower(name)
		if name == "" || seen[key] {
			continue
		}
		seen[key] = true

		tag, err := findOrCreateTag(ctx, name)
		if err != nil {
			return err
		}
		tags = append(tags, tag)
	}

	if _, err := model.Sync(ctx, contact, "tags", model.Keys(tags)); err != nil {
		return fmt.Errorf("syncing tags for contact %d: %w", contact.ID, err)
	}
	contact.Tags = tags

	return nil
}

func RecordLifecycleChange(ctx context.Context, contact *models.Contact, from *models.LifecycleStage, user *models.User) error {
	change := models.LifecycleChange{
		ContactID: contact.ID,
		FromStage: from,
		ToStage:   contact.LifecycleStage,
		ChangedAt: date.Now(ctx),
	}
	if user != nil {
		change.UserID = &user.ID
	}
	if err := model.Create(ctx, &change); err != nil {
		return err
	}

	if from == nil {
		return nil
	}

	return TouchActivity(ctx, contact.ID, "Lifecycle stage set to "+contact.LifecycleStage.Label(), change.ChangedAt)
}

// TouchActivity sets the contact's last activity, unless it already has a later one.
func TouchActivity(ctx context.Context, contactID int64, activity string, at time.Time) error {
	_, err := model.Query[models.Contact]().
		WhereEq("id", contactID).
		WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereNull("last_activity_at").OrWhereLe("last_activity_at", at)
		}).
		Update(ctx, db.Values{"last_activity": activity, "last_activity_at": at})

	return err
}

// UnlinkReports detaches the contacts that report to this one, for when it moves to another company.
func UnlinkReports(ctx context.Context, contact *models.Contact) error {
	_, err := model.Query[models.Contact]().
		WhereEq("reports_to_id", contact.ID).
		Update(ctx, db.Values{"reports_to_id": nil})

	return err
}

func findOrCreateTag(ctx context.Context, name string) (models.Tag, error) {
	tag, err := model.Query[models.Tag]().WhereEq("normalized_name", strings.ToLower(name)).First(ctx)
	if err == nil {
		return tag, nil
	}
	if !db.IsNotFound(err) {
		return tag, err
	}

	tag = models.Tag{Name: name}

	return tag, model.Create(ctx, &tag)
}

// companyForEmail finds the company whose domain matches the email's, when settings allow it.
func companyForEmail(ctx context.Context, email string) (*int64, error) {
	settings, err := models.CurrentSettings(ctx)
	if err != nil || settings == nil || !settings.AutoAssociateCompanies {
		return nil, err
	}

	_, domain, _ := strings.Cut(models.NormalizeEmail(email), "@")
	if slices.Contains(settings.FreeMailDomains.V, domain) {
		return nil, nil
	}

	company, err := model.Query[models.Company]().WhereEq("domain", domain).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &company.ID, nil
}

// checkReportsTo rejects a manager who isn't at the contact's company, is the contact, or reports to them.
func checkReportsTo(ctx context.Context, reportsToID, companyID *int64, contactID int64) error {
	if reportsToID == nil {
		return nil
	}
	if *reportsToID == contactID {
		return invalid("reports_to_id", "A contact can't report to themselves.")
	}

	manager, err := model.Find[models.Contact](ctx, *reportsToID)
	if err != nil {
		return err
	}
	if companyID == nil || !sameID(manager.CompanyID, companyID) {
		return invalid("reports_to_id", "The contact this one reports to must be at the same company.")
	}

	seen := map[int64]bool{}
	for above := manager.ReportsToID; above != nil && !seen[*above]; {
		if *above == contactID {
			return invalid("reports_to_id", manager.DisplayName()+" already reports to this contact.")
		}
		seen[*above] = true
		next, err := db.Table("contacts").WhereEq("id", *above).Value[*int64](ctx, "reports_to_id")
		if err != nil {
			return err
		}
		above = next
	}

	return nil
}

// Unique rules see the email before it's lowercased, so a differently cased duplicate reaches the index.
func failContactSave(err error) error {
	if db.IsUniqueViolation(err) {
		return invalid("email", "A contact with this email already exists.")
	}

	return err
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

func sameID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}

// Invalid reports a validation error on one field, for handlers that check input after r.Validate.
func Invalid(field, message string) error {
	return invalid(field, message)
}
