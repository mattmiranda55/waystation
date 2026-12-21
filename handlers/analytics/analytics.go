// Package analytics is the reporting page for email, audience, rep activity and the lifecycle funnel.
package analytics

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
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

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	if filters.Range == "" {
		filters.Range = "30d"
	}
	if filters.Source == "" {
		filters.Source = "all"
	}
	period, err := actions.AnalyticsPeriod(r, filters.Range)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	email, err := actions.EmailReport(r, period, filters.Source)
	if err != nil {
		return web.Fail(err)
	}
	audience, err := actions.AudienceReport(r, period)
	if err != nil {
		return web.Fail(err)
	}
	reps, err := actions.RepReport(r, period)
	if err != nil {
		return web.Fail(err)
	}
	funnel, err := actions.FunnelReport(r, period)
	if err != nil {
		return web.Fail(err)
	}
	dashboards, err := actions.EditableDashboards(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Analytics/Index", inertia.Props{
		"filters":    filters,
		"timezone":   settings.Timezone,
		"dashboards": dashboards,
		"email":      email,
		"audience":   audience,
		"reps":       reps,
		"funnel":     funnel,
	})
}
