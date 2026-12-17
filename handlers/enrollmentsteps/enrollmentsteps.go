// Package enrollmentsteps changes the fillable steps of one contact's way through a sequence.
package enrollmentsteps

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func find(r *web.Request) (models.Enrollment, error) {
	enrollment, err := model.Query[models.Enrollment]().
		With("contact").
		WhereEq("sequence_id", r.PathValue("sequence")).
		FromRoute(r, "enrollment")
	if err != nil {
		return enrollment, err
	}

	return enrollment, auth.Authorize(r, models.UpdateContact(enrollment.Contact))
}

func Store(r *web.Request) *web.Response {
	enrollment, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	change, err := r.Validate[actions.StepChange]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeEnrollmentStep(r, &enrollment, &change); err != nil {
		return web.Fail(err)
	}
	titles := map[models.EnrollmentStepKind]string{
		models.SwapStep:   "Template swapped",
		models.RemoveStep: "Step removed",
		models.AddStep:    "Step added",
	}
	inertia.Flash(r, "toast", map[string]string{"title": titles[change.Kind] + " for " + enrollment.Contact.DisplayName(), "color": "success"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	enrollment, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	change, err := model.Query[models.EnrollmentStep]().WhereEq("enrollment_id", enrollment.ID).FromRoute(r, "step")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UndoEnrollmentStep(r, &enrollment, &change); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Change undone for " + enrollment.Contact.DisplayName(), "color": "neutral"})

	return web.Back()
}
