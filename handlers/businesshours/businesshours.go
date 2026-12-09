// Package businesshours saves when sequence emails to the signed-in user's contacts may go out.
package businesshours

import (
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Change struct {
	Days  []string `json:"days"`
	Start string   `json:"start"`
	End   string   `json:"end"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Days, rule.Required.Message("Pick at least one day."), rule.Each(rule.In(models.Weekdays...), rule.Distinct)),
		rule.Field(&f.Start, rule.Required, rule.Regex(`^([01]\d|2[0-3]):[0-5]\d$`)),
		rule.Field(&f.End, rule.Required, rule.Regex(`^([01]\d|2[0-3]):[0-5]\d$`)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	if form.End <= form.Start {
		return web.Invalid("end", "End time must be after the start time.")
	}

	days := slices.DeleteFunc(slices.Clone(models.Weekdays), func(day string) bool { return !slices.Contains(form.Days, day) })

	err = model.Update(r, models.CurrentUser(r), db.Values{
		"business_days":  db.NewJSON(days),
		"business_start": form.Start,
		"business_end":   form.End,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Business hours saved", "color": "success"})

	return web.Back()
}
