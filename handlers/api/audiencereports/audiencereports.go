package audiencereports

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/api"
)

// Get audience report. Contact totals and how each list and segment grew.
func Show(r *web.Request) *web.Response {
	filters, err := r.Query[api.ReportFilters]()
	if err != nil {
		return web.Fail(err)
	}
	period, err := api.ReportPeriod(r, filters.Range)
	if err != nil {
		return web.Fail(err)
	}
	report, err := actions.AudienceReport(r, period)
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(report)
}
