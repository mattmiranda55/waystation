package companies

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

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
	form, err := r.Validate[actions.NewCompany]()
	if err != nil {
		return web.Fail(err)
	}

	company, err := actions.CreateCompany(r, form)
	if err != nil {
		return web.Fail(err)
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

	form, err := r.Validate[actions.CompanyChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateCompany(r, &company, form); err != nil {
		return web.Fail(err)
	}

	return api.Item(company)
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
