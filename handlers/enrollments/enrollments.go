// Package enrollments adds contacts to an active sequence and takes them out.
package enrollments

import (
	"fmt"
	"net/http"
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
	"app/models"
)

type Enrollment struct {
	Source    string  `json:"source"`
	Contacts  []int64 `json:"contacts"`
	SegmentID *int64  `json:"segment_id"`
	Start     string  `json:"start"`
}

func (f *Enrollment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Source, rule.Required, rule.In("contacts", "segment")),
		rule.Field(&f.Contacts, rule.Max(1000)),
		rule.Field(&f.Start, rule.Required, rule.DateFormat(time.DateOnly)),
	)
}

func Store(r *web.Request) *web.Response {
	sequence, err := model.FromRoute[models.Sequence](r, "sequence")
	if err != nil {
		return web.Fail(err)
	}
	if sequence.Status != models.SequenceActive {
		return web.Abortf(http.StatusConflict, "Contacts can only be enrolled while the sequence is active.")
	}

	form, err := r.Validate[Enrollment]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	start, past, err := startTime(r, form.Start, user)
	if err != nil {
		return web.Fail(err)
	}
	if past {
		return web.Invalid("start", "Pick today or a later day.")
	}

	contacts := db.Table("contacts")
	switch form.Source {
	case "contacts":
		if len(form.Contacts) == 0 {
			return web.Invalid("contacts", "Pick at least one contact.")
		}
		contacts = contacts.WhereIn("contacts.id", form.Contacts)
	case "segment":
		if form.SegmentID == nil {
			return web.Invalid("segment_id", "Pick a segment.")
		}
		segment, err := model.Query[models.List]().WhereEq("kind", models.SegmentList).Find(r, *form.SegmentID)
		if err != nil {
			return web.Fail(err)
		}
		contacts = contacts.WhereIn("contacts.id", db.Table("list_members").Select("contact_id").WhereEq("list_id", segment.ID))
	}

	enrolled, err := actions.Enroll(r, &sequence, contacts, start, user)
	if err != nil {
		return web.Fail(err)
	}
	if enrolled == 0 {
		return web.Invalid(form.Source, "None of these contacts can be enrolled right now.")
	}

	title := fmt.Sprintf("%d contacts enrolled", enrolled)
	if enrolled == 1 {
		title = "1 contact enrolled"
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

// startTime is now for today, or midnight in the user's timezone for a later day. Sends still wait for the owner's business hours.
func startTime(r *web.Request, value string, user *models.User) (start time.Time, past bool, err error) {
	location, err := time.LoadLocation(user.Timezone)
	if err != nil {
		return time.Time{}, false, err
	}
	now := date.Now(r)
	today := now.In(location).Format(time.DateOnly)
	if value < today {
		return time.Time{}, true, nil
	}
	if value == today {
		return now, false, nil
	}
	start, err = time.ParseInLocation(time.DateOnly, value, location)

	return start, false, err
}

func Destroy(r *web.Request) *web.Response {
	enrollment, err := model.Query[models.Enrollment]().
		With("contact", "sequence").
		WhereEq("sequence_id", r.PathValue("sequence")).
		FromRoute(r, "enrollment")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateContact(enrollment.Contact)); err != nil {
		if err := auth.Authorize(r, models.UpdateSequence(enrollment.Sequence)); err != nil {
			return web.Fail(err)
		}
	}
	if enrollment.Status != models.EnrollmentActive && enrollment.Status != models.EnrollmentPaused {
		return web.Abortf(http.StatusConflict, "This contact already left the sequence.")
	}

	if err := actions.Unenroll(r, &enrollment); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": fmt.Sprintf("%s unenrolled", enrollment.Contact.DisplayName()), "color": "neutral"})

	return web.Back()
}
