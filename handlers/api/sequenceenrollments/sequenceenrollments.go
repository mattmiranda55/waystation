package sequenceenrollments

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

type Filters struct {
	Status    models.EnrollmentStatus `json:"status"`
	ContactID *int64                  `json:"contact_id"`
	Limit     int                     `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.EnrollmentStatuses...)),
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

func Index(r *web.Request) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Enrollment]().WhereEq("sequence_id", sequence.ID)
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.ContactID != nil {
		query = query.WhereEq("contact_id", *filters.ContactID)
	}

	enrollments, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(enrollments)
}
