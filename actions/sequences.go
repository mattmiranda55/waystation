package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SequenceStepInput struct {
	ID         int64           `json:"id"`
	Type       models.StepType `json:"type"`
	Subject    string          `json:"subject"`
	Body       string          `json:"body"`
	SameThread bool            `json:"same_thread"`
	Days       int             `json:"days"`
	TaskType   models.TaskType `json:"task_type"`
	Title      string          `json:"title"`
	Note       string          `json:"note"`
}

func (s *SequenceStepInput) Rules() validation.Rules {
	return validation.For(s,
		rule.Field(&s.Type, rule.Required, rule.In(models.EmailStep, models.WaitStep, models.TaskStep)),
		rule.Field(&s.Subject, rule.Max(255)),
		rule.Field(&s.Body, rule.Max(20000)),
		rule.Field(&s.Days, rule.When(s.Type == models.WaitStep, rule.Between(1, 60))),
		rule.Field(&s.TaskType, rule.When(s.Type == models.TaskStep, rule.In(models.TaskTypes...))),
		rule.Field(&s.Title, rule.Max(255)),
		rule.Field(&s.Note, rule.Max(2000)),
	)
}

type SequenceChanges struct {
	Name                   string              `json:"name"`
	Steps                  []SequenceStepInput `json:"steps"`
	StopOnReply            bool                `json:"stop_on_reply"`
	UnenrollCompanyOnReply bool                `json:"unenroll_company_on_reply"`
	IncludeUnsubscribeLink bool                `json:"include_unsubscribe_link"`
}

func (f *SequenceChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.Steps, rule.Max(50)),
	)
}

// SequenceProblems lists what keeps the sequence from sending, keyed by the field to show each one on.
func SequenceProblems(name string, steps []SequenceStepInput) validation.Errors {
	var problems validation.Errors
	if strings.TrimSpace(name) == "" {
		problems.Add("name", "Give the sequence a name.")
	}

	emails := 0
	for i, step := range steps {
		switch step.Type {
		case models.EmailStep:
			if (emails == 0 || !step.SameThread) && strings.TrimSpace(step.Subject) == "" {
				problems.Add(fmt.Sprintf("steps.%d.subject", i), "Add a subject.")
			}
			if strings.TrimSpace(step.Body) == "" {
				problems.Add(fmt.Sprintf("steps.%d.body", i), "Write the message.")
			}
			emails++
		case models.TaskStep:
			if strings.TrimSpace(step.Title) == "" {
				problems.Add(fmt.Sprintf("steps.%d.title", i), "Add a title so the owner knows what to do.")
			}
		}
	}
	if emails == 0 {
		problems.Add("steps", "Add at least one email step.")
	}
	if len(steps) > 0 && steps[len(steps)-1].Type == models.WaitStep {
		problems.Add("steps", "A sequence can't end with a wait.")
	}

	return problems
}

// SaveSequence writes the name, settings and steps. Steps keep their row when the form sends back their ID.
func SaveSequence(ctx context.Context, sequence *models.Sequence, changes SequenceChanges) error {
	if sequence.Status != models.SequenceDraft {
		if problems := SequenceProblems(changes.Name, changes.Steps); len(problems) > 0 {
			return &web.InputError{Fields: problems}
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		err := model.Update(ctx, sequence, db.Values{
			"name":                      strings.TrimSpace(changes.Name),
			"stop_on_reply":             changes.StopOnReply,
			"unenroll_company_on_reply": changes.StopOnReply && changes.UnenrollCompanyOnReply,
			"include_unsubscribe_link":  changes.IncludeUnsubscribeLink,
		})
		if err != nil {
			return err
		}

		steps, err := SequenceSteps(ctx, sequence.ID)
		if err != nil {
			return err
		}
		existing := map[int64]*models.SequenceStep{}
		for i := range steps {
			existing[steps[i].ID] = &steps[i]
		}

		kept := []int64{}
		for position, input := range changes.Steps {
			values := stepValues(input, position)
			if step, ok := existing[input.ID]; ok {
				if err := model.Update(ctx, step, values); err != nil {
					return err
				}
				kept = append(kept, step.ID)
				continue
			}
			values["sequence_id"] = sequence.ID
			id, err := db.Table("sequence_steps").InsertGetID(ctx, withTimestamps(ctx, values))
			if err != nil {
				return err
			}
			kept = append(kept, id)
		}

		_, err = db.Table("sequence_steps").WhereEq("sequence_id", sequence.ID).WhereNotIn("id", kept).Delete(ctx)

		return err
	})
}

func stepValues(input SequenceStepInput, position int) db.Values {
	values := db.Values{
		"position": position, "type": string(input.Type),
		"subject": "", "body": nil, "same_thread": false, "days": 0, "task_type": string(models.TodoTask), "title": "", "note": nil,
	}
	switch input.Type {
	case models.EmailStep:
		values["subject"] = strings.TrimSpace(input.Subject)
		values["body"] = input.Body
		values["same_thread"] = input.SameThread
	case models.WaitStep:
		values["days"] = input.Days
	case models.TaskStep:
		values["task_type"] = string(input.TaskType)
		values["title"] = strings.TrimSpace(input.Title)
		if note := strings.TrimSpace(input.Note); note != "" {
			values["note"] = note
		}
	}

	return values
}

func withTimestamps(ctx context.Context, values db.Values) db.Values {
	now := date.Now(ctx)
	values["created_at"], values["updated_at"] = now, now

	return values
}

// StepInputs turns stored steps back into the form's shape.
func StepInputs(steps []models.SequenceStep) []SequenceStepInput {
	inputs := make([]SequenceStepInput, len(steps))
	for i, step := range steps {
		inputs[i] = SequenceStepInput{
			ID: step.ID, Type: step.Type, Subject: step.Subject, SameThread: step.SameThread,
			Days: step.Days, TaskType: step.TaskType, Title: step.Title,
		}
		if step.Body != nil {
			inputs[i].Body = *step.Body
		}
		if step.Note != nil {
			inputs[i].Note = *step.Note
		}
	}

	return inputs
}

// SequenceSteps loads the sequence's steps in order.
func SequenceSteps(ctx context.Context, sequenceID int64) ([]models.SequenceStep, error) {
	return model.Query[models.SequenceStep]().WhereEq("sequence_id", sequenceID).OrderBy("position").OrderBy("id").Get(ctx)
}

// SequenceMergeFields lists the merge fields a sequence email may use.
func SequenceMergeFields(ctx context.Context) ([]string, error) {
	fields := []string{"contact.first_name", "contact.last_name", "contact.email", "contact.job_title"}
	custom, err := model.Query[models.CustomField]().OrderBy("label").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, field := range custom {
		if field.Entity == models.ContactField {
			fields = append(fields, "contact.custom."+field.Key)
		}
	}
	fields = append(fields, "company.name", "company.domain")
	for _, field := range custom {
		if field.Entity == models.CompanyField {
			fields = append(fields, "company.custom."+field.Key)
		}
	}

	return append(fields, "owner.first_name", "owner.name", "owner.signature", "unsubscribe_url"), nil
}
