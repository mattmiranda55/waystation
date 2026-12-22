package contacts

import (
	"strings"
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

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Contact]().WhereNull("hidden_at").With("tags")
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
			WhereEq("tags.normalized_name", strings.ToLower(filters.Tag)).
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
	form, err := r.Validate[actions.NewContact]()
	if err != nil {
		return web.Fail(err)
	}

	contact, err := actions.CreateContact(r, form)
	if err != nil {
		return web.Fail(err)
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

	form, err := r.Validate[actions.ContactChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.UpdateContact(r, &contact, form); err != nil {
		return web.Fail(err)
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

	if err := actions.DeleteContact(r, &contact, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
