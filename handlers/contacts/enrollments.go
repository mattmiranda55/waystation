package contacts

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/props"
)

type nextStep struct {
	Label string    `json:"label"`
	At    time.Time `json:"at"`
}

type contactEnrollment struct {
	ID          int64                   `json:"id"`
	Sequence    props.Ref               `json:"sequence"`
	Status      models.EnrollmentStatus `json:"status"`
	Step        int                     `json:"step"`
	Steps       int                     `json:"steps"`
	Next        *nextStep               `json:"next"`
	EnrolledAt  time.Time               `json:"enrolled_at"`
	EndedAt     *time.Time              `json:"ended_at"`
	CanUnenroll bool                    `json:"can_unenroll"`
}

// contactEnrollments is every sequence the contact was enrolled in, newest first. Unenrolled ones are left out, as on the sequence page.
func contactEnrollments(r *web.Request, contact *models.Contact, editable models.Editable) ([]contactEnrollment, error) {
	enrollments, err := model.Query[models.Enrollment]().
		With("sequence").
		WhereEq("contact_id", contact.ID).
		WhereNe("status", models.EnrollmentUnenrolled).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	steps := map[int64][]models.SequenceStep{}
	rows := make([]contactEnrollment, len(enrollments))
	for i, enrollment := range enrollments {
		if _, ok := steps[enrollment.SequenceID]; !ok {
			if steps[enrollment.SequenceID], err = actions.SequenceSteps(r, enrollment.SequenceID); err != nil {
				return nil, err
			}
		}
		row := contactEnrollment{
			ID:         enrollment.ID,
			Sequence:   props.Ref{ID: enrollment.Sequence.ID, Name: enrollment.Sequence.Name},
			Status:     enrollment.Status,
			EnrolledAt: enrollment.CreatedAt,
			EndedAt:    enrollment.FinishedAt,
		}
		if enrollment.Status == models.EnrollmentActive || enrollment.Status == models.EnrollmentPaused {
			row.CanUnenroll = editable.Allows(contact.OwnerID) || editable.Allows(&enrollment.Sequence.OwnerID)
		}
		for _, step := range steps[enrollment.SequenceID] {
			if step.Type == models.WaitStep {
				continue
			}
			row.Steps++
			if row.Next == nil && step.Position >= enrollment.NextPosition && enrollment.Status == models.EnrollmentActive && enrollment.NextStepAt != nil {
				row.Next = &nextStep{Label: stepLabel(step), At: *enrollment.NextStepAt}
			}
		}
		row.Step = enrollment.CurrentStep(row.Steps)
		rows[i] = row
	}

	return rows, nil
}

func stepLabel(step models.SequenceStep) string {
	if step.Type == models.TaskStep {
		return step.Title
	}
	if step.Subject == "" {
		return "Reply in the same thread"
	}

	return step.Subject
}

// enrollableSequences is the active sequences the contact can be enrolled in from their page.
func enrollableSequences(r *web.Request) ([]props.Ref, error) {
	sequences, err := model.Query[models.Sequence]().WhereEq("status", models.SequenceActive).OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}
	refs := make([]props.Ref, len(sequences))
	for i, sequence := range sequences {
		refs[i] = props.Ref{ID: sequence.ID, Name: sequence.Name}
	}

	return refs, nil
}

// today is the date in the user's timezone, which enrolling from the contact page starts on.
func today(r *web.Request) (string, error) {
	loc, err := time.LoadLocation(models.CurrentUser(r).Timezone)
	if err != nil {
		return "", err
	}

	return date.Now(r).In(loc).Format(time.DateOnly), nil
}
