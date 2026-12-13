// Package leads takes inbound leads from API sources, each signed in with its own key.
package leads

import (
	"io"
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/middleware"
	"app/support/api"
)

// Store creates a lead.
//
// Sign the request with an API lead source's key. Send a JSON object with the lead's email and any other fields:
// name or first_name and last_name, company, job_title and contact custom field keys fill in the contact, and every
// field shows on the lead. A missing or invalid email returns 422.
func Store(r *web.Request) *web.Response {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	if err != nil {
		return web.Fail(err)
	}
	submission, err := actions.ParseSubmission(body)
	if err != nil {
		return web.Abortf(http.StatusBadRequest, "Send the lead as a JSON object.")
	}

	lead, err := actions.ReceiveLead(r, middleware.LeadSource(r), submission, actions.LeadOptions{})
	if err != nil {
		return web.Fail(err)
	}

	return api.Created(lead)
}
