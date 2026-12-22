package actions

import (
	"context"
	"fmt"
	"slices"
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
	Fillable   bool            `json:"fillable"`
	TemplateID *int64          `json:"sales_template_id"`
	Version    *int            `json:"template_version"`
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
	TrackOpens             bool                `json:"track_opens"`
	TrackClicks            bool                `json:"track_clicks"`
}

func (f *SequenceChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.Steps, rule.Max(50)),
	)
}

// SequenceProblems lists what keeps the sequence from sending, keyed by the field to show each one on.
func SequenceProblems(ctx context.Context, name string, steps []SequenceStepInput) (validation.Errors, error) {
	var problems validation.Errors
	if strings.TrimSpace(name) == "" {
		problems.Add("name", "Give the sequence a name.")
	}
	ids := []int64{}
	for _, step := range steps {
		if step.Type == models.EmailStep && step.TemplateID != nil {
			ids = append(ids, *step.TemplateID)
		}
	}
	bank, err := BankVersions(ctx, ids)
	if err != nil {
		return nil, err
	}

	emails := 0
	for i, step := range steps {
		switch step.Type {
		case models.EmailStep:
			key := fmt.Sprintf("steps.%d.", i)
			switch {
			case step.TemplateID != nil:
				versions, ok := bank[*step.TemplateID]
				if !ok {
					problems.Add(key+"sales_template_id", "Pick a template from the bank.")
				} else if step.Version == nil || !slices.Contains(versions, *step.Version) {
					problems.Add(key+"template_version", "Pick a published version.")
				}
			case step.Fillable:
				problems.Add(key+"sales_template_id", "Pick a default template from the bank.")
			default:
				if (emails == 0 || !step.SameThread) && strings.TrimSpace(step.Subject) == "" {
					problems.Add(key+"subject", "Add a subject.")
				}
				if strings.TrimSpace(step.Body) == "" {
					problems.Add(key+"body", "Write the message.")
				}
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

	return problems, nil
}

// BankVersions lists the published version numbers of each of these templates that's in the bank.
func BankVersions(ctx context.Context, templateIDs []int64) (map[int64][]int, error) {
	bank := map[int64][]int{}
	if len(templateIDs) == 0 {
		return bank, nil
	}
	versions, err := model.Query[models.SalesTemplateVersion]().
		WhereIn("sales_template_id", templateIDs).
		WhereIn("sales_template_id", db.Table("sales_templates").Select("id").WhereEq("shared", true)).
		OrderBy("number").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, version := range versions {
		bank[version.SalesTemplateID] = append(bank[version.SalesTemplateID], version.Number)
	}

	return bank, nil
}

// SaveSequence writes the name, settings and steps. Steps keep their row when the form sends back their ID.
func SaveSequence(ctx context.Context, sequence *models.Sequence, changes SequenceChanges) error {
	if sequence.Status != models.SequenceDraft {
		problems, err := SequenceProblems(ctx, changes.Name, changes.Steps)
		if err != nil {
			return err
		}
		if len(problems) > 0 {
			return &web.InputError{Fields: problems}
		}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		err := model.Update(ctx, sequence, db.Values{
			"name":                      strings.TrimSpace(changes.Name),
			"stop_on_reply":             changes.StopOnReply,
			"unenroll_company_on_reply": changes.StopOnReply && changes.UnenrollCompanyOnReply,
			"include_unsubscribe_link":  changes.IncludeUnsubscribeLink,
			"track_opens":               changes.TrackOpens,
			"track_clicks":              changes.TrackClicks,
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
		"fillable": false, "sales_template_id": nil, "template_version": nil,
	}
	switch input.Type {
	case models.EmailStep:
		values["same_thread"] = input.SameThread
		values["fillable"] = input.Fillable
		if input.TemplateID != nil || input.Fillable {
			values["sales_template_id"] = input.TemplateID
			values["template_version"] = input.Version
		} else {
			values["subject"] = strings.TrimSpace(input.Subject)
			values["body"] = input.Body
		}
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
			Fillable: step.Fillable, TemplateID: step.SalesTemplateID, Version: step.TemplateVersion,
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

// DuplicateSequence copies the settings and steps into a new draft that belongs to user. Nobody is enrolled in it.
func DuplicateSequence(ctx context.Context, sequence *models.Sequence, user *models.User) (models.Sequence, error) {
	copied := models.Sequence{
		Name:                   truncate(sequence.Name, 248) + " (copy)",
		Status:                 models.SequenceDraft,
		OwnerID:                user.ID,
		StopOnReply:            sequence.StopOnReply,
		UnenrollCompanyOnReply: sequence.UnenrollCompanyOnReply,
		IncludeUnsubscribeLink: sequence.IncludeUnsubscribeLink,
		TrackOpens:             sequence.TrackOpens,
		TrackClicks:            sequence.TrackClicks,
	}
	err := db.Transaction(ctx, func(tx context.Context) error {
		if err := model.Create(tx, &copied); err != nil {
			return err
		}
		steps, err := SequenceSteps(tx, sequence.ID)
		if err != nil {
			return err
		}
		for _, step := range steps {
			step.ID, step.SequenceID = 0, copied.ID
			step.CreatedAt, step.UpdatedAt = copied.CreatedAt, copied.UpdatedAt
			if err := model.Create(tx, &step); err != nil {
				return err
			}
		}

		return nil
	})

	return copied, err
}
