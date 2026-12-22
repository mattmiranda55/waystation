// Package embedcompanies shows a company, its contacts and their org chart inside another app.
package embedcompanies

import (
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/props"
)

type Lookup struct {
	Domain string `json:"domain"`
}

func (f *Lookup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Domain, rule.Required, rule.Max(255)))
}

// Index looks the company up by domain, for host apps that don't store Waystation IDs.
func Index(r *web.Request) *web.Response {
	lookup, err := r.Query[Lookup]()
	if err != nil {
		return web.Fail(err)
	}
	company, err := model.Query[models.Company]().With("owner").WithCountQuery("contacts", models.VisibleContacts).
		WhereEq("domain", strings.ToLower(strings.TrimSpace(lookup.Domain))).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	return show(r, &company)
}

func Show(r *web.Request) *web.Response {
	company, err := model.Query[models.Company]().With("owner").WithCountQuery("contacts", models.VisibleContacts).FromRoute(r, "company")
	if err != nil {
		return web.Fail(err)
	}

	return show(r, &company)
}

type contact struct {
	ID             int64                 `json:"id"`
	Name           string                `json:"name"`
	Email          string                `json:"email"`
	JobTitle       *string               `json:"job_title"`
	LifecycleStage models.LifecycleStage `json:"lifecycle_stage"`
	Owner          *props.Ref            `json:"owner"`
	ReportsTo      *int64                `json:"reports_to"`
}

func show(r *web.Request, company *models.Company) *web.Response {
	custom, err := props.CustomValues(r, models.CompanyField, company.CustomFields.V)
	if err != nil {
		return web.Fail(err)
	}
	people, err := model.Query[models.Contact]().WhereNull("hidden_at").With("owner").WhereEq("company_id", company.ID).OrderBy("sort_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	contacts := make([]contact, len(people))
	for i, person := range people {
		contacts[i] = contact{
			ID:             person.ID,
			Name:           person.DisplayName(),
			Email:          person.Email,
			JobTitle:       person.JobTitle,
			LifecycleStage: person.LifecycleStage,
			Owner:          props.UserRef(person.Owner),
			ReportsTo:      person.ReportsToID,
		}
	}

	return inertia.Render("Embed/Company", inertia.Props{
		"appUrl": urls.To(r, fmt.Sprintf("/companies/%d", company.ID)),
		"company": map[string]any{
			"id":             company.ID,
			"name":           company.Name,
			"domain":         company.Domain,
			"owner":          props.UserRef(company.Owner),
			"contacts_count": *company.ContactsCount,
			"properties":     custom,
		},
		"contacts": contacts,
	})
}
