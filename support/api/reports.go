package api

import (
	"cmp"
	"context"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/actions"
)

type ReportFilters struct {
	Range string `json:"range"`
}

func (f *ReportFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Range, rule.In(actions.AnalyticsRanges...)))
}

// ReportPeriod is the range a report covers, the last 30 days unless the request names another.
func ReportPeriod(ctx context.Context, name string) (actions.Period, error) {
	return actions.AnalyticsPeriod(ctx, cmp.Or(name, "30d"))
}
