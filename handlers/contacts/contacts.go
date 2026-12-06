package contacts

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

type Filters struct {
	Email          string                `json:"email"`
	OwnerID        *int64                `json:"owner_id"`
	CompanyID      *int64                `json:"company_id"`
	LifecycleStage models.LifecycleStage `json:"lifecycle_stage"`
	Tag            string                `json:"tag"`
	UpdatedSince   *time.Time            `json:"updated_since"`
	Limit          int                   `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.LifecycleStage, rule.In(models.LifecycleStages...)),
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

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

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Contact]().With("tags")
	if filters.Email != "" {
		query = query.WhereEq("normalized_email", models.NormalizeEmail(filters.Email))
	}
	if filters.OwnerID != nil {
		query = query.WhereEq("owner_id", *filters.OwnerID)
	}
	if filters.CompanyID != nil {
		query = query.WhereEq("company_id", *filters.CompanyID)
	}
	if filters.LifecycleStage != "" {
		query = query.WhereEq("lifecycle_stage", filters.LifecycleStage)
	}
	if filters.Tag != "" {
		tagged := db.Table("contact_tag").
			Join("tags", "tags.id", "=", "contact_tag.tag_id").
			WhereRaw("lower(tags.name) = lower(?)", filters.Tag).
			Select("contact_tag.contact_id")
		query = query.WhereIn("id", tagged)
	}
	if filters.UpdatedSince != nil {
		query = query.WhereGe("updated_at", *filters.UpdatedSince)
	}

	contacts, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(contacts)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewContact]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	ownerID := &user.ID
	if form.OwnerID.Present {
		ownerID = form.OwnerID.Value
	}

	if res := checkReportsTo(r, form.ReportsToID, form.CompanyID, 0); res != nil {
		return res
	}

	customFields, invalid, err := actions.MergeCustomFields(r, models.ContactField, nil, form.CustomFields)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	contact := models.Contact{
		Email:           form.Email,
		NormalizedEmail: models.NormalizeEmail(form.Email),
		Name:            form.Name,
		JobTitle:        form.JobTitle,
		CompanyID:       form.CompanyID,
		ReportsToID:     form.ReportsToID,
		OwnerID:         ownerID,
		LifecycleStage:  form.LifecycleStage,
		Source:          form.Source,
		CustomFields:    db.NewJSON(customFields),
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &contact); err != nil {
			return err
		}
		if err := actions.RecordLifecycleChange(ctx, &contact, nil, user); err != nil {
			return err
		}

		return actions.SyncTags(ctx, &contact, form.Tags)
	})
	if err != nil {
		return failSave(err)
	}

	return api.Created(contact)
}

func Show(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().With("tags").FromRoute(r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(contact)
}

func Update(r *web.Request) *web.Response {
	contact, err := model.Query[models.Contact]().With("tags").FromRoute(r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateContact(&contact)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ContactChanges]()
	if err != nil {
		return web.Fail(err)
	}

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
		if res := checkReportsTo(r, reportsToID, companyID, contact.ID); res != nil {
			return res
		}
	}

	if form.CustomFields != nil {
		customFields, invalid, err := actions.MergeCustomFields(r, models.ContactField, contact.CustomFields.V, form.CustomFields)
		if err != nil {
			return web.Fail(err)
		}
		if len(invalid) > 0 {
			return web.InvalidErrors(invalid)
		}
		changes["custom_fields"] = db.NewJSON(customFields)
	}

	previousStage := contact.LifecycleStage

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &contact, changes); err != nil {
			return err
		}

		if contact.LifecycleStage != previousStage {
			if err := actions.RecordLifecycleChange(ctx, &contact, &previousStage, models.CurrentUser(r)); err != nil {
				return err
			}
		}

		if movedCompany {
			if err := actions.UnlinkReports(ctx, &contact); err != nil {
				return err
			}
		}

		if tags, sent := form.Tags.Get(); sent {
			return actions.SyncTags(ctx, &contact, tags)
		}

		return nil
	})
	if err != nil {
		return failSave(err)
	}

	return api.Item(contact)
}

func Destroy(r *web.Request) *web.Response {
	contact, err := model.FromRoute[models.Contact](r, "contact")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteContact(&contact)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &contact); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// checkReportsTo returns a validation response when the manager isn't at the contact's company, or is the contact.
func checkReportsTo(r *web.Request, reportsToID, companyID *int64, contactID int64) *web.Response {
	if reportsToID == nil {
		return nil
	}
	if *reportsToID == contactID {
		return web.Invalid("reports_to_id", "A contact can't report to themselves.")
	}

	manager, err := model.Find[models.Contact](r, *reportsToID)
	if err != nil {
		return web.Fail(err)
	}
	if companyID == nil || !sameID(manager.CompanyID, companyID) {
		return web.Invalid("reports_to_id", "The contact this one reports to must be at the same company.")
	}

	return nil
}

// Unique rules see the email before it's lowercased, so a differently cased duplicate reaches the index...
func failSave(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "A contact with this email already exists.")
	}

	return web.Fail(err)
}

func sameID(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}
