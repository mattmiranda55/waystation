// Package enrollmentreassignments gives contacts whose owner left a new owner, which resumes their paused enrollments.
package enrollmentreassignments

import (
	"fmt"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Reassignment struct {
	EnrollmentID *int64 `json:"enrollment_id"`
	FromUserID   *int64 `json:"from_user_id"`
	ToUserID     int64  `json:"to_user_id"`
}

func (f *Reassignment) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ToUserID, rule.Required))
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !user.LeadsTeam() {
		return web.Abortf(http.StatusForbidden, "Only admins and managers can reassign contacts.")
	}
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Reassignment]()
	if err != nil {
		return web.Fail(err)
	}

	owner, err := model.Query[models.User]().WhereEq("status", models.Active).Find(r, form.ToUserID)
	if db.IsNotFound(err) {
		return web.Invalid("to_user_id", "Pick an active rep.")
	}
	if err != nil {
		return web.Fail(err)
	}

	paused := db.Table("enrollments").
		WhereEq("sequence_id", sequence.ID).
		WhereEq("status", models.EnrollmentPaused).
		WhereEq("note", actions.OwnerLeft)
	switch {
	case form.EnrollmentID != nil:
		paused = paused.WhereEq("id", *form.EnrollmentID)
	case form.FromUserID != nil:
		paused = paused.WhereIn("contact_id", db.Table("contacts").Select("id").WhereEq("owner_id", *form.FromUserID))
	default:
		return web.Invalid("enrollment_id", "Pick the enrollments to reassign.")
	}
	editable, err := models.EditableBy(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if !editable.All {
		paused = paused.WhereIn("contact_id", db.Table("contacts").Select("id").WhereIn("owner_id", editable.Owners))
	}
	contactIDs, err := paused.Pluck[int64](r, "contact_id")
	if err != nil {
		return web.Fail(err)
	}
	if len(contactIDs) == 0 {
		return web.Abortf(http.StatusConflict, "These enrollments aren't waiting for a new owner.")
	}

	if err := actions.Reassign(r, contactIDs, &owner); err != nil {
		return web.Fail(err)
	}

	title := fmt.Sprintf("%d contacts reassigned to %s", len(contactIDs), owner.Name)
	if len(contactIDs) == 1 {
		title = "1 contact reassigned to " + owner.Name
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
