package emailreports

import (
	"cmp"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/support/api"
)

type Filters struct {
	Range  string `json:"range"`
	Source string `json:"source"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Range, rule.In(actions.AnalyticsRanges...)),
		rule.Field(&f.Source, rule.In(actions.EmailSources...)),
	)
}

// Get email report. Totals, a series over time and each broadcast's results. Source is broadcasts, drips or all.
func Show(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	period, err := api.ReportPeriod(r, filters.Range)
	if err != nil {
		return web.Fail(err)
	}
	report, err := actions.EmailReport(r, period, cmp.Or(filters.Source, "all"))
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(report)
}
