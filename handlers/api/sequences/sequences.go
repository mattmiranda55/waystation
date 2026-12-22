package sequences

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/api"
)

type Filters struct {
	Status  models.SequenceStatus `json:"status"`
	OwnerID *int64                `json:"owner_id"`
	Limit   int                   `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In(models.SequenceStatuses...)),
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Sequence]()
	if filters.Status != "" {
		query = query.WhereEq("status", filters.Status)
	}
	if filters.OwnerID != nil {
		query = query.WhereEq("owner_id", *filters.OwnerID)
	}

	sequences, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(sequences)
}

func Show(r *web.Request) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	sequence.Steps, err = model.Query[models.SequenceStep]().WhereEq("sequence_id", sequence.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(sequence)
}
