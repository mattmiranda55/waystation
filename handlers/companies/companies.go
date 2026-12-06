package companies

import (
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

const domainPattern = `(?i)^([a-z0-9-]+\.)+[a-z]{2,}$`

type Filters struct {
	Domain       string     `json:"domain" transform:"lowercase"`
	OwnerID      *int64     `json:"owner_id"`
	UpdatedSince *time.Time `json:"updated_since"`
	Limit        int        `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

type NewCompany struct {
	Name         string         `json:"name"`
	Domain       *string        `json:"domain" transform:"lowercase"`
	OwnerID      *int64         `json:"owner_id"`
	CustomFields map[string]any `json:"custom_fields"`
}

func (f *NewCompany) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Domain, rule.Max(255), rule.Regex(domainPattern), model.Unique[models.Company]()),
		rule.Field(&f.OwnerID, model.Exists[models.User]()),
	)
}

type CompanyChanges struct {
	Name         validation.Sometimes[string]  `json:"name"`
	Domain       validation.Sometimes[*string] `json:"domain" transform:"lowercase"`
	OwnerID      validation.Sometimes[*int64]  `json:"owner_id"`
	CustomFields map[string]any                `json:"custom_fields"`
}

func (f *CompanyChanges) Rules(r *web.Request) (validation.Rules, error) {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Domain, rule.Max(255), rule.Regex(domainPattern), model.Unique[models.Company]().Ignore(company)),
		rule.Field(&f.OwnerID, model.Exists[models.User]()),
	), nil
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Company]()
	if filters.Domain != "" {
		query = query.WhereEq("domain", filters.Domain)
	}
	if filters.OwnerID != nil {
		query = query.WhereEq("owner_id", *filters.OwnerID)
	}
	if filters.UpdatedSince != nil {
		query = query.WhereGe("updated_at", *filters.UpdatedSince)
	}

	companies, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(companies)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewCompany]()
	if err != nil {
		return web.Fail(err)
	}

	customFields, invalid, err := actions.MergeCustomFields(r, models.CompanyField, nil, form.CustomFields)
	if err != nil {
		return web.Fail(err)
	}
	if len(invalid) > 0 {
		return web.InvalidErrors(invalid)
	}

	company := models.Company{
		Name:         form.Name,
		Domain:       form.Domain,
		OwnerID:      form.OwnerID,
		CustomFields: db.NewJSON(customFields),
	}
	if err := model.Create(r, &company); err != nil {
		return failSave(err)
	}

	return api.Created(company)
}

func Show(r *web.Request) *web.Response {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(company)
}

func Update(r *web.Request) *web.Response {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateCompany(&company)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[CompanyChanges]()
	if err != nil {
		return web.Fail(err)
	}

	changes := db.Values{
		"name":     form.Name,
		"domain":   form.Domain,
		"owner_id": form.OwnerID,
	}

	if form.CustomFields != nil {
		customFields, invalid, err := actions.MergeCustomFields(r, models.CompanyField, company.CustomFields.V, form.CustomFields)
		if err != nil {
			return web.Fail(err)
		}
		if len(invalid) > 0 {
			return web.InvalidErrors(invalid)
		}
		changes["custom_fields"] = db.NewJSON(customFields)
	}

	if err := model.Update(r, &company, changes); err != nil {
		return failSave(err)
	}

	return api.Item(company)
}

// Unique rules see the domain before it's lowercased, so a differently cased duplicate reaches the index...
func failSave(err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return web.Invalid("domain", "The domain has already been taken.")
	}

	return web.Fail(err)
}

func Destroy(r *web.Request) *web.Response {
	company, err := model.FromRoute[models.Company](r, "company")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteCompany(&company)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &company); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
