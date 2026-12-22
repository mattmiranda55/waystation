// Package search finds contacts and companies for the search box that opens from any page.
package search

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const limit = 6

type Query struct {
	Search string `json:"q"`
}

func (f *Query) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Search, rule.Max(255)))
}

type match struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	contacts, companies := []match{}, []match{}
	search := strings.TrimSpace(query.Search)
	if search == "" {
		return web.JSON(map[string]any{"contacts": contacts, "companies": companies})
	}
	pattern := "%" + search + "%"

	people, err := model.Query[models.Contact]().
		Scope(models.VisibleContacts).
		WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		}).
		OrderBy("sort_name").OrderBy("id").Limit(limit).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, contact := range people {
		contacts = append(contacts, match{ID: contact.ID, Name: contact.DisplayName(), Detail: contact.Email})
	}

	found, err := model.Query[models.Company]().
		WhereGroup(func(q *model.Builder[models.Company]) *model.Builder[models.Company] {
			return q.WhereLike("name", pattern, false).OrWhereLike("domain", pattern, false)
		}).
		OrderBy("normalized_name").OrderBy("id").Limit(limit).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, company := range found {
		detail := ""
		if company.Domain != nil {
			detail = *company.Domain
		}
		companies = append(companies, match{ID: company.ID, Name: company.Name, Detail: detail})
	}

	return web.JSON(map[string]any{"contacts": contacts, "companies": companies})
}
