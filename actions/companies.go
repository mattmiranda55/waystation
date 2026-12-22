package actions

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const domainPattern = `(?i)^([a-z0-9-]+\.)+[a-z]{2,}$`

type NewCompany struct {
	Name         string                       `json:"name"`
	Domain       *string                      `json:"domain" transform:"lowercase"`
	OwnerID      validation.Sometimes[*int64] `json:"owner_id"`
	CustomFields map[string]any               `json:"custom_fields"`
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

// CreateCompany saves a validated company. The current user owns it unless the form names an owner.
func CreateCompany(r *web.Request, form NewCompany) (models.Company, error) {
	userID := models.CurrentUser(r).ID
	ownerID := &userID
	if form.OwnerID.Present {
		ownerID = form.OwnerID.Value
	}
	if err := CheckActiveUser(r, "owner_id", ownerID, &userID); err != nil {
		return models.Company{}, err
	}

	customFields, err := mergeCustomFields(r, models.CompanyField, nil, form.CustomFields)
	if err != nil {
		return models.Company{}, err
	}

	company := models.Company{
		Name:         form.Name,
		Domain:       form.Domain,
		OwnerID:      ownerID,
		CustomFields: db.NewJSON(customFields),
	}
	if err := model.Create(r, &company); err != nil {
		return models.Company{}, failCompanySave(err)
	}

	return company, nil
}

func UpdateCompany(r *web.Request, company *models.Company, form CompanyChanges) error {
	if ownerID, sent := form.OwnerID.Get(); sent {
		if err := CheckActiveUser(r, "owner_id", ownerID, company.OwnerID); err != nil {
			return err
		}
	}

	changes := db.Values{
		"name":     form.Name,
		"domain":   form.Domain,
		"owner_id": form.OwnerID,
	}

	if form.CustomFields != nil {
		customFields, err := mergeCustomFields(r, models.CompanyField, company.CustomFields.V, form.CustomFields)
		if err != nil {
			return err
		}
		changes["custom_fields"] = db.NewJSON(customFields)
	}

	return failCompanySave(model.Update(r, company, changes))
}

// Unique rules see the domain before it's lowercased, so a differently cased duplicate reaches the index.
func failCompanySave(err error) error {
	if db.IsUniqueViolation(err) {
		return invalid("domain", "The domain has already been taken.")
	}

	return err
}
