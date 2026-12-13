// Package leadstatuses qualifies or rejects a batch of leads, or moves them back to new.
package leadstatuses

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StatusForm struct {
	Leads  []int64           `json:"leads"`
	Status models.LeadStatus `json:"status"`
	Reason *string           `json:"reason"`
	Note   *string           `json:"note"`
}

func (f *StatusForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Leads, rule.Required, rule.Max(1000)),
		rule.Field(&f.Status, rule.Required, rule.In(models.LeadStatuses...)),
		rule.Field(&f.Note, rule.Max(2000)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[StatusForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"status": form.Status, "rejection_reason": nil, "rejection_note": nil}
	if form.Status == models.RejectedLead {
		if form.Reason == nil || !slices.Contains(models.RejectReasons, *form.Reason) {
			return web.Fail(actions.Invalid("reason", "Choose a reason."))
		}
		note := ""
		if form.Note != nil {
			note = strings.TrimSpace(*form.Note)
		}
		if *form.Reason == "Other" && note == "" {
			return web.Fail(actions.Invalid("note", "Add a note when the reason is Other."))
		}
		values["rejection_reason"] = *form.Reason
		if note != "" {
			values["rejection_note"] = note
		}
	}

	leads, err := model.Query[models.InboundLead]().With("contact").WhereIn("id", form.Leads).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	editable, err := models.EditableBy(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	for _, lead := range leads {
		if !editable.Allows(lead.Contact.OwnerID) {
			return web.Abortf(http.StatusForbidden, "You can only change leads whose contact you can edit.")
		}
	}

	if _, err := model.Query[models.InboundLead]().WhereIn("id", model.Keys(leads)).Update(r, values); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
