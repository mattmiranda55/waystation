package repreports

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/api"
)

// Get rep report. Sequence emails, replies, tasks and leads worked for each rep.
func Show(r *web.Request) *web.Response {
	filters, err := r.Query[api.ReportFilters]()
	if err != nil {
		return web.Fail(err)
	}
	period, err := api.ReportPeriod(r, filters.Range)
	if err != nil {
		return web.Fail(err)
	}
	report, err := actions.RepReport(r, period)
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(report)
}
