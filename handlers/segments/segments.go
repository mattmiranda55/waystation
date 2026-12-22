package segments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/lists"
	"app/models"
	"app/support/props"
)

type SegmentForm struct {
	Name        string                  `json:"name"`
	Description *string                 `json:"description"`
	Match       models.Match            `json:"match"`
	Groups      []models.ConditionGroup `json:"groups"`
}

func (f *SegmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name for the segment."), rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
	)
}

func (f *SegmentForm) rules() models.SegmentRules {
	return models.SegmentRules{Match: f.Match, Groups: f.Groups}
}

func Create(r *web.Request) *web.Response {
	segment := models.List{
		Kind:  models.SegmentList,
		Rules: new(db.NewJSON(models.SegmentRules{Match: models.MatchAll, Groups: []models.ConditionGroup{}})),
		Owner: models.CurrentUser(r),
	}

	return edit(r, &segment)
}

func Store(r *web.Request) *web.Response {
	form, err := validate(r)
	if err != nil {
		return web.Fail(err)
	}

	segment := models.List{
		Name:        form.Name,
		Kind:        models.SegmentList,
		Description: form.Description,
		OwnerID:     models.CurrentUser(r).ID,
		Rules:       new(db.NewJSON(form.rules())),
	}
	err = db.Transaction(r, func(tx context.Context) error {
		if err := model.Create(tx, &segment); err != nil {
			return err
		}

		return actions.RefreshSegment(tx, &segment)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Saved " + segment.Name, "color": "success"})

	return web.Redirect(fmt.Sprintf("/segments/%d/edit", segment.ID))
}

func Edit(r *web.Request) *web.Response {
	segment, err := model.Query[models.List]().With("owner").WhereEq("kind", models.SegmentList).FromRoute(r, "segment")
	if err != nil {
		return web.Fail(err)
	}

	return edit(r, &segment)
}

func Update(r *web.Request) *web.Response {
	segment, err := model.Query[models.List]().WhereEq("kind", models.SegmentList).FromRoute(r, "segment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateList(&segment)); err != nil {
		return web.Fail(err)
	}

	form, err := validate(r)
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		err := model.Update(tx, &segment, db.Values{
			"name":        form.Name,
			"description": form.Description,
			"rules":       db.NewJSON(form.rules()),
		})
		if err != nil {
			return err
		}

		return actions.RefreshSegment(tx, &segment)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Saved " + segment.Name, "color": "success"})

	return web.Back()
}

func validate(r *web.Request) (SegmentForm, error) {
	form, err := r.Validate[SegmentForm]()
	if err != nil {
		return form, err
	}

	fields, err := actions.SegmentRuleFields(r)
	if err != nil {
		return form, err
	}

	return form, actions.CheckRules(form.rules(), fields)
}

func edit(r *web.Request, segment *models.List) *web.Response {
	fields, err := actions.SegmentRuleFields(r)
	if err != nil {
		return web.Fail(err)
	}

	// Rules saved against a field that's gone or changed still open, with the conditions to fix marked.
	problems := map[string]string{}
	preview := actions.SegmentPreview{Sample: []actions.SampleContact{}}
	if input, ok := errors.AsType[*web.InputError](actions.CheckRules(segment.Rules.V, fields)); ok {
		for _, problem := range input.Fields {
			problems[problem.Field] = problem.Messages[0]
		}
	} else if preview, err = actions.PreviewSegment(r, segment.Rules.V, fields); err != nil {
		return web.Fail(err)
	}

	saved, err := db.Table("list_members").WhereEq("list_id", segment.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	usedBy, err := lists.BroadcastsUsing(r, segment.ID)
	if err != nil {
		return web.Fail(err)
	}

	var id *int64
	var updatedAt, nextComputedAt *time.Time
	if segment.ID != 0 {
		id, updatedAt = &segment.ID, &segment.UpdatedAt
		nextComputedAt = new(date.Now(r).Truncate(time.Hour).Add(time.Hour))
	}

	return inertia.Render("Segments/Edit", inertia.Props{
		"segment": map[string]any{
			"id":          id,
			"name":        segment.Name,
			"description": segment.Description,
			"match":       segment.Rules.V.Match,
			"groups":      segment.Rules.V.Groups,
			"owner":       props.UserRef(segment.Owner),
			"updated_at":  updatedAt,
			"used_by":     usedBy,
		},
		"fields":   fields,
		"problems": problems,
		"preview": map[string]any{
			"count":            preview.Count,
			"saved_count":      saved,
			"total_contacts":   preview.TotalContacts,
			"suppressed":       preview.Suppressed,
			"sample":           preview.Sample,
			"last_computed_at": segment.ComputedAt,
			"next_computed_at": nextComputedAt,
		},
	})
}
