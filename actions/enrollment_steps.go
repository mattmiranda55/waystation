package actions

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// upcoming is what an enrollment does next: a sequence step, possibly swapped for one contact, or a step the rep
// added. Position is where the enrollment stands once removed steps and their waits are skipped.
type upcoming struct {
	step     *models.SequenceStep
	swap     *models.EnrollmentStep
	added    *models.EnrollmentStep
	skipped  []models.EnrollmentStep
	position int
}

func loadEnrollmentSteps(ctx context.Context, enrollmentID int64) ([]models.EnrollmentStep, error) {
	return model.Query[models.EnrollmentStep]().WhereEq("enrollment_id", enrollmentID).OrderBy("id").Get(ctx)
}

// finishedSteps is the steps the enrollment already sent an email or created a task for. After a reorder these can
// sit ahead of the enrollment's position, and they're skipped so a contact never gets the same step twice.
func finishedSteps(ctx context.Context, enrollmentID int64) (map[int64]bool, error) {
	sent, err := db.Table("sequence_messages").WhereEq("enrollment_id", enrollmentID).WhereNotNull("sequence_step_id").Pluck[int64](ctx, "sequence_step_id")
	if err != nil {
		return nil, err
	}
	tasks, err := db.Table("tasks").WhereEq("enrollment_id", enrollmentID).WhereNotNull("sequence_step_id").Pluck[int64](ctx, "sequence_step_id")
	if err != nil {
		return nil, err
	}
	finished := map[int64]bool{}
	for _, id := range append(sent, tasks...) {
		finished[id] = true
	}

	return finished, nil
}

// nextUpcoming finds the enrollment's next step. done is true when nothing is left.
func nextUpcoming(steps []models.SequenceStep, changes []models.EnrollmentStep, from int, finished map[int64]bool) (next upcoming, done bool) {
	positions := map[int64]int{}
	for _, step := range steps {
		positions[step.ID] = step.Position
	}
	removed := map[int64]models.EnrollmentStep{}
	swaps := map[int64]*models.EnrollmentStep{}
	added := []*models.EnrollmentStep{}
	for i := range changes {
		change := &changes[i]
		switch change.Kind {
		case models.RemoveStep:
			removed[change.SequenceStepID] = *change
		case models.SwapStep:
			swaps[change.SequenceStepID] = change
		case models.AddStep:
			if change.SentAt == nil {
				added = append(added, change)
			}
		}
	}
	slices.SortStableFunc(added, func(a, b *models.EnrollmentStep) int {
		return cmp.Compare(positions[a.SequenceStepID], positions[b.SequenceStepID])
	})

	next.position = from
	for {
		for _, change := range added {
			if positions[change.SequenceStepID] < next.position {
				next.added = change
				return next, false
			}
		}

		index := slices.IndexFunc(steps, func(step models.SequenceStep) bool { return step.Position >= next.position })
		if index < 0 {
			return next, true
		}
		step := steps[index]
		if change, ok := removed[step.ID]; ok {
			next.skipped = append(next.skipped, change)
			next.position = step.Position + 1
			continue
		}
		if finished[step.ID] {
			next.position = step.Position + 1
			continue
		}
		if step.Type == models.WaitStep && index+1 < len(steps) {
			following := steps[index+1]
			if change, ok := removed[following.ID]; ok {
				next.skipped = append(next.skipped, change)
				next.position = following.Position + 1
				continue
			}
			if finished[following.ID] {
				next.position = following.Position + 1
				continue
			}
		}

		next.step = &step
		next.swap = swaps[step.ID]
		next.position = step.Position
		return next, false
	}
}

// emailContent is what one send uses: the step's own words or a template version.
type emailContent struct {
	Subject    string
	Body       string
	SameThread bool
	TemplateID *int64
	Version    *int
}

func templateContent(ctx context.Context, templateID int64, version *int) (emailContent, error) {
	query := model.Query[models.SalesTemplateVersion]().WhereEq("sales_template_id", templateID)
	if version != nil {
		query = query.WhereEq("number", *version)
	}
	found, err := query.OrderByDesc("number").First(ctx)
	if err != nil {
		return emailContent{}, err
	}

	return emailContent{Subject: found.Subject, Body: found.Body, TemplateID: &templateID, Version: &found.Number}, nil
}

// stepContent picks what a sequence step sends: the rep's swap, the author's template version, or the step's own words.
func stepContent(ctx context.Context, step *models.SequenceStep, swap *models.EnrollmentStep) (emailContent, error) {
	var content emailContent
	var err error
	switch {
	case swap != nil:
		content, err = templateContent(ctx, *swap.SalesTemplateID, swap.LockedVersion)
	case step.SalesTemplateID != nil:
		content, err = templateContent(ctx, *step.SalesTemplateID, step.TemplateVersion)
	default:
		content = emailContent{Subject: step.Subject}
		if step.Body != nil {
			content.Body = *step.Body
		}
	}
	content.SameThread = step.SameThread

	return content, err
}

type StepChange struct {
	Kind          models.EnrollmentStepKind `json:"kind"`
	StepID        int64                     `json:"step_id"`
	Days          int                       `json:"days"`
	TemplateID    int64                     `json:"sales_template_id"`
	LockedVersion *int                      `json:"locked_version"`
}

func (c *StepChange) Rules() validation.Rules {
	needsTemplate := c.Kind == models.SwapStep || c.Kind == models.AddStep
	return validation.For(c,
		rule.Field(&c.Kind, rule.Required, rule.In(models.SwapStep, models.RemoveStep, models.AddStep)),
		rule.Field(&c.StepID, rule.Required),
		rule.Field(&c.Days, rule.When(c.Kind == models.AddStep, rule.Between(0, 60))),
		rule.Field(&c.TemplateID, rule.When(needsTemplate, rule.Message(rule.Required, "Pick a template from the bank."))),
	)
}

// ChangeEnrollmentStep swaps, removes or adds a fillable step for one contact. A swap or remove replaces any earlier
// change to that step, and neither can touch a step the contact has already reached.
func ChangeEnrollmentStep(ctx context.Context, enrollment *models.Enrollment, change *StepChange) error {
	if !slices.Contains(openStatuses, enrollment.Status) {
		return invalid("step_id", "This contact is no longer in the sequence.")
	}
	step, err := model.Query[models.SequenceStep]().WhereEq("sequence_id", enrollment.SequenceID).Find(ctx, change.StepID)
	if db.IsNotFound(err) {
		return invalid("step_id", "That step is no longer in the sequence.")
	}
	if err != nil {
		return err
	}
	finished, err := finishedSteps(ctx, enrollment.ID)
	if err != nil {
		return err
	}

	if change.Kind == models.AddStep {
		if step.Position < enrollment.NextPosition-1 {
			return invalid("step_id", "Pick a step the contact hasn't passed yet.")
		}
	} else {
		if step.Type != models.EmailStep || !step.Fillable {
			return invalid("step_id", "Only fillable steps can be changed for one contact.")
		}
		if step.Position < enrollment.NextPosition || finished[step.ID] {
			return invalid("step_id", "This step already went out.")
		}
	}
	if change.Kind != models.RemoveStep {
		bank, err := BankVersions(ctx, []int64{change.TemplateID})
		if err != nil {
			return err
		}
		versions, ok := bank[change.TemplateID]
		if !ok {
			return invalid("sales_template_id", "Pick a template from the bank.")
		}
		if change.LockedVersion != nil && !slices.Contains(versions, *change.LockedVersion) {
			return invalid("locked_version", "Pick a published version.")
		}
	}

	row := models.EnrollmentStep{EnrollmentID: enrollment.ID, Kind: change.Kind, SequenceStepID: step.ID}
	if change.Kind != models.RemoveStep {
		row.SalesTemplateID = &change.TemplateID
		row.LockedVersion = change.LockedVersion
	}
	if change.Kind == models.AddStep {
		row.Days = change.Days
	}

	return db.Transaction(ctx, func(tx context.Context) error {
		if change.Kind != models.AddStep {
			if err := clearStepChange(tx, enrollment.ID, step.ID); err != nil {
				return err
			}
		}
		return model.Create(tx, &row)
	})
}

func clearStepChange(ctx context.Context, enrollmentID, stepID int64) error {
	_, err := db.Table("enrollment_steps").
		WhereEq("enrollment_id", enrollmentID).
		WhereEq("sequence_step_id", stepID).
		WhereIn("kind", []models.EnrollmentStepKind{models.SwapStep, models.RemoveStep}).
		Delete(ctx)

	return err
}

// UndoEnrollmentStep takes back a change that hasn't gone out: an added step is deleted, and a swapped or removed
// step goes back to what the author set.
func UndoEnrollmentStep(ctx context.Context, enrollment *models.Enrollment, change *models.EnrollmentStep) error {
	if change.SentAt != nil || change.WaitedAt != nil {
		return invalid("change", "This step is already under way.")
	}
	if change.Kind != models.AddStep {
		position, err := db.Table("sequence_steps").WhereEq("id", change.SequenceStepID).Value[int](ctx, "position")
		if err != nil {
			return err
		}
		if position < enrollment.NextPosition {
			return invalid("change", "This step already went out.")
		}
	}

	return model.Delete(ctx, change)
}

// PlanRow is one line of a contact's way through a sequence, as the rep sees it.
type PlanRow struct {
	StepID     int64                      `json:"step_id"`
	ChangeID   *int64                     `json:"change_id"`
	Type       models.StepType            `json:"type"`
	Number     int                        `json:"number"`
	Days       int                        `json:"days"`
	Title      string                     `json:"title"`
	Fillable   bool                       `json:"fillable"`
	Added      bool                       `json:"added"`
	Change     *models.EnrollmentStepKind `json:"change"`
	Template   *PlanTemplate              `json:"template"`
	Done       bool                       `json:"done"`
	Changeable bool                       `json:"changeable"`
	AddAfter   bool                       `json:"add_after"`
}

type PlanTemplate struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Version *int   `json:"version"`
	Locked  bool   `json:"locked"`
}

// EnrollmentPlan lists the sequence's steps with this contact's changes in place, and whether each can still change.
func EnrollmentPlan(ctx context.Context, enrollment *models.Enrollment) ([]PlanRow, error) {
	steps, err := SequenceSteps(ctx, enrollment.SequenceID)
	if err != nil {
		return nil, err
	}
	changes, err := model.Query[models.EnrollmentStep]().With("sales_template").WhereEq("enrollment_id", enrollment.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	names := map[int64]string{}
	ids := []int64{}
	for _, step := range steps {
		if step.SalesTemplateID != nil {
			ids = append(ids, *step.SalesTemplateID)
		}
	}
	templates, err := model.Query[models.SalesTemplate]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, template := range templates {
		names[template.ID] = template.Name
	}
	open := slices.Contains(openStatuses, enrollment.Status)
	finished, err := finishedSteps(ctx, enrollment.ID)
	if err != nil {
		return nil, err
	}

	rows := []PlanRow{}
	number := 0
	for _, step := range steps {
		row := PlanRow{StepID: step.ID, Type: step.Type, Days: step.Days, Fillable: step.Fillable, Done: step.Position < enrollment.NextPosition || finished[step.ID]}
		if step.Type != models.WaitStep {
			number++
			row.Number = number
		}
		switch step.Type {
		case models.EmailStep:
			row.Title = step.Subject
			if step.SalesTemplateID != nil {
				row.Template = &PlanTemplate{ID: *step.SalesTemplateID, Name: names[*step.SalesTemplateID], Version: step.TemplateVersion, Locked: true}
			}
		case models.TaskStep:
			row.Title = step.Title
		}
		for i := range changes {
			change := changes[i]
			if change.SequenceStepID != step.ID || change.Kind == models.AddStep {
				continue
			}
			row.ChangeID = &change.ID
			row.Change = &change.Kind
			if change.Kind == models.SwapStep {
				row.Template = &PlanTemplate{ID: change.SalesTemplate.ID, Name: change.SalesTemplate.Name, Version: change.LockedVersion, Locked: change.LockedVersion != nil}
			}
		}
		row.Changeable = open && step.Fillable && !row.Done
		row.AddAfter = open && step.Position >= enrollment.NextPosition-1
		rows = append(rows, row)

		for i := range changes {
			change := changes[i]
			if change.SequenceStepID != step.ID || change.Kind != models.AddStep {
				continue
			}
			rows = append(rows, PlanRow{
				StepID: step.ID, ChangeID: &change.ID, Type: models.EmailStep, Days: change.Days, Added: true,
				Template:   &PlanTemplate{ID: change.SalesTemplate.ID, Name: change.SalesTemplate.Name, Version: change.LockedVersion, Locked: change.LockedVersion != nil},
				Done:       change.SentAt != nil,
				Changeable: open && change.SentAt == nil && change.WaitedAt == nil,
			})
		}
	}

	return rows, nil
}

// markSkipped records that removed steps were passed over, so they can't be undone afterwards.
func markSkipped(ctx context.Context, skipped []models.EnrollmentStep, now time.Time) error {
	for i := range skipped {
		if skipped[i].SentAt != nil {
			continue
		}
		if err := model.Update(ctx, &skipped[i], db.Values{"sent_at": now}); err != nil {
			return err
		}
	}

	return nil
}
