// Package tasks is each person's task list, and their team's for managers and admins.
package tasks

import (
	"context"
	"fmt"
	"strings"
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
	"app/support/order"
	"app/support/props"
	"app/support/tables"
)

type Filters struct {
	View          string `json:"view"`
	Type          string `json:"type"`
	Team          bool   `json:"team"`
	PerPage       int    `json:"per_page"`
	ContactSearch string `json:"contact_search"`
	Contact       *int64 `json:"contact"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.View, rule.In("overdue", "today", "upcoming", "completed")),
		rule.Field(&f.Type, rule.In("all", "call", "email", "todo")),
		rule.Field(&f.PerPage, rule.In(25, 50, 100, 250)),
	)
}

var ExportColumns = []props.ExportColumn{
	{Key: "title", Label: "Task"},
	{Key: "type", Label: "Type"},
	{Key: "contact", Label: "Contact"},
	{Key: "email", Label: "Email"},
	{Key: "company", Label: "Company"},
	{Key: "sequence", Label: "Sequence"},
	{Key: "owner", Label: "Owner"},
	{Key: "due_at", Label: "Due"},
	{Key: "completed_at", Label: "Completed"},
	{Key: "note", Label: "Note"},
}

// Day is the start and end of today in the user's timezone, which the views split tasks by.
type Day struct {
	Start, End time.Time
}

func Today(r *web.Request) (Day, error) {
	loc, err := time.LoadLocation(models.CurrentUser(r).Timezone)
	if err != nil {
		return Day{}, err
	}
	now := date.Now(r).In(loc)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)

	return Day{Start: start, End: start.AddDate(0, 0, 1)}, nil
}

// Scoped is the tasks the filters cover in every view: the user's own, or their team tree's when a manager shows the team.
func Scoped(ctx context.Context, user *models.User, filters Filters) (*model.Builder[models.Task], error) {
	query := model.Query[models.Task]()
	if !filters.Team || !user.LeadsTeam() {
		query = query.WhereEq("assignee_id", user.ID)
	} else if user.Role != models.Admin {
		team, err := models.TeamOf(ctx, user.ID)
		if err != nil {
			return nil, err
		}
		query = query.WhereIn("assignee_id", team)
	}
	if filters.Type != "all" {
		query = query.WhereEq("type", filters.Type)
	}

	return query, nil
}

// InView narrows tasks to one tab and sorts them the way that tab reads.
func InView(query *model.Builder[models.Task], view string, day Day) *model.Builder[models.Task] {
	switch view {
	case "overdue":
		return query.WhereNull("completed_at").Where("due_at", "<", day.Start).OrderBy("due_at").OrderBy("id")
	case "today":
		return query.WhereNull("completed_at").Where("due_at", ">=", day.Start).Where("due_at", "<", day.End).OrderBy("due_at").OrderBy("id")
	case "upcoming":
		query = query.WhereNull("completed_at").WhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.Where("due_at", ">=", day.End).OrWhereGroup(func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
				return q.WhereNull("due_at")
			})
		})
		return order.NullsLast(query, "due_at", db.Asc).OrderBy("id")
	}

	return query.WhereNotNull("completed_at").OrderByDesc("completed_at").OrderByDesc("id")
}

func Index(r *web.Request) *web.Response {
	filters := Filters{View: "today", Type: "all", PerPage: 25}
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	day, err := Today(r)
	if err != nil {
		return web.Fail(err)
	}

	scoped, err := Scoped(r, user, filters)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int{}
	for _, view := range []string{"overdue", "today", "upcoming", "completed"} {
		total, err := InView(scoped, view, day).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		counts[view] = total
	}

	page, err := InView(scoped, filters.View, day).
		With("contact.company", "assignee").
		Paginate(r, r.Page(filters.PerPage))
	if err != nil {
		return web.Fail(err)
	}
	sequences, err := Sequences(r, page.Items())
	if err != nil {
		return web.Fail(err)
	}
	options, err := contactOptions(r, filters)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tasks/Index", inertia.Props{
		"filters":        map[string]any{"view": filters.View, "type": filters.Type, "team": filters.Team && user.LeadsTeam(), "sort": ""},
		"counts":         counts,
		"canViewTeam":    user.LeadsTeam(),
		"tasks":          tables.From(page, func(task models.Task) row { return toRow(task, sequences) }),
		"contactOptions": options,
		"newFor":         filters.Contact,
		"exportColumns":  ExportColumns,
	})
}

type contactRef struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Email string  `json:"email"`
	Phone *string `json:"phone"`
}

// SequenceRef is where a sequence task came from: the sequence, and which of its steps made it.
type SequenceRef struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Step  int    `json:"step"`
	Steps int    `json:"steps"`
}

type row struct {
	ID          int64           `json:"id"`
	Type        models.TaskType `json:"type"`
	Title       string          `json:"title"`
	Note        *string         `json:"note"`
	Contact     *contactRef     `json:"contact"`
	Company     *props.Ref      `json:"company"`
	Sequence    *SequenceRef    `json:"sequence"`
	Owner       *props.Ref      `json:"owner"`
	DueAt       *time.Time      `json:"due_at"`
	CompletedAt *time.Time      `json:"completed_at"`
}

func toRow(task models.Task, sequences map[int64]SequenceRef) row {
	out := row{
		ID:          task.ID,
		Type:        task.Type,
		Title:       task.Title,
		Note:        task.Note,
		Owner:       props.UserRef(task.Assignee),
		DueAt:       task.DueAt,
		CompletedAt: task.CompletedAt,
	}
	if contact := task.Contact; contact != nil {
		out.Contact = &contactRef{ID: contact.ID, Name: contact.DisplayName(), Email: contact.Email}
		if phone, ok := contact.CustomFields.V["phone"].(string); ok && phone != "" {
			out.Contact.Phone = &phone
		}
		out.Company = props.CompanyRef(contact.Company)
	}
	if sequence, ok := sequences[task.ID]; ok {
		out.Sequence = &sequence
	}

	return out
}

// Sequences finds the sequence and step behind each task a sequence created, keyed by task ID.
func Sequences(r *web.Request, tasks []models.Task) (map[int64]SequenceRef, error) {
	enrollmentIDs := []int64{}
	for _, task := range tasks {
		if task.EnrollmentID != nil {
			enrollmentIDs = append(enrollmentIDs, *task.EnrollmentID)
		}
	}
	refs := map[int64]SequenceRef{}
	if len(enrollmentIDs) == 0 {
		return refs, nil
	}
	enrollments, err := model.Query[models.Enrollment]().With("sequence").WhereIn("id", enrollmentIDs).Get(r)
	if err != nil {
		return nil, err
	}

	steps := map[int64][]models.SequenceStep{}
	for _, enrollment := range enrollments {
		if _, ok := steps[enrollment.SequenceID]; ok {
			continue
		}
		if steps[enrollment.SequenceID], err = actions.SequenceSteps(r, enrollment.SequenceID); err != nil {
			return nil, err
		}
	}

	for _, task := range tasks {
		for _, enrollment := range enrollments {
			if task.EnrollmentID == nil || enrollment.ID != *task.EnrollmentID {
				continue
			}
			ref := SequenceRef{ID: enrollment.SequenceID, Name: enrollment.Sequence.Name}
			for _, step := range steps[enrollment.SequenceID] {
				if step.Type == models.WaitStep {
					continue
				}
				ref.Steps++
				if task.SequenceStepID != nil && step.ID == *task.SequenceStepID {
					ref.Step = ref.Steps
				}
			}
			refs[task.ID] = ref
		}
	}

	return refs, nil
}

func contactOptions(r *web.Request, filters Filters) ([]map[string]any, error) {
	query := model.Query[models.Contact]().WhereNull("hidden_at").With("company", "owner").OrderBy("sort_name").Limit(50)
	if search := strings.TrimSpace(filters.ContactSearch); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Contact]) *model.Builder[models.Contact] {
			return q.WhereLike("name", pattern, false).OrWhereLike("email", pattern, false)
		})
	}
	contacts, err := query.Get(r)
	if err != nil {
		return nil, err
	}
	if filters.Contact != nil {
		chosen, err := model.Query[models.Contact]().With("company", "owner").Find(r, *filters.Contact)
		if err != nil {
			return nil, err
		}
		contacts = append([]models.Contact{chosen}, contacts...)
	}

	options := []map[string]any{}
	seen := map[int64]bool{}
	for _, contact := range contacts {
		if seen[contact.ID] {
			continue
		}
		seen[contact.ID] = true
		owner := models.CurrentUser(r).Name
		if contact.Owner != nil && contact.Owner.Status == models.Active {
			owner = contact.Owner.Name
		}
		var company *string
		if contact.Company != nil {
			company = &contact.Company.Name
		}
		options = append(options, map[string]any{"id": contact.ID, "name": contact.DisplayName(), "company": company, "owner": owner})
	}

	return options, nil
}

type TaskForm struct {
	Type      models.TaskType `json:"type"`
	ContactID *int64          `json:"contact_id"`
	Title     string          `json:"title"`
	Note      *string         `json:"note"`
	DueDate   string          `json:"due_date"`
	DueTime   string          `json:"due_time"`
}

func (f *TaskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.TaskTypes...)),
		rule.Field(&f.ContactID, model.Exists[models.Contact]()),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Note, rule.Max(65535)),
		rule.Field(&f.DueDate, rule.Required, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.DueTime, rule.Required, rule.DateFormat("15:04")),
	)
}

// due reads the form's date and time as the user's local time.
func (f *TaskForm) due(user *models.User) (time.Time, error) {
	loc, err := time.LoadLocation(user.Timezone)
	if err != nil {
		return time.Time{}, err
	}

	return time.ParseInLocation(time.DateOnly+" 15:04", f.DueDate+" "+f.DueTime, loc)
}

func (f *TaskForm) values(user *models.User) (db.Values, error) {
	due, err := f.due(user)
	if err != nil {
		return nil, err
	}
	var note *string
	if f.Note != nil && strings.TrimSpace(*f.Note) != "" {
		note = new(strings.TrimSpace(*f.Note))
	}

	return db.Values{
		"type":       f.Type,
		"contact_id": f.ContactID,
		"title":      strings.TrimSpace(f.Title),
		"note":       note,
		"due_at":     due,
	}, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TaskForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ContactID == nil {
		return web.Fail(actions.Invalid("contact_id", "Choose a contact."))
	}
	user := models.CurrentUser(r)
	contact, err := model.Query[models.Contact]().With("owner").Find(r, *form.ContactID)
	if err != nil {
		return web.Fail(err)
	}
	due, err := form.due(user)
	if err != nil {
		return web.Fail(err)
	}

	// Tasks go to the contact's owner, or to whoever adds them when the contact has no active owner.
	assignee := user.ID
	if contact.Owner != nil && contact.Owner.Status == models.Active {
		assignee = contact.Owner.ID
	}
	task := models.Task{AssigneeID: assignee, ContactID: &contact.ID, Type: form.Type, Title: strings.TrimSpace(form.Title), DueAt: &due}
	if form.Note != nil && strings.TrimSpace(*form.Note) != "" {
		task.Note = new(strings.TrimSpace(*form.Note))
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	title := "Task added"
	if assignee != user.ID {
		title = "Task added for " + contact.Owner.Name
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TaskForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ContactID == nil && task.ContactID != nil {
		return web.Fail(actions.Invalid("contact_id", "Choose a contact."))
	}
	values, err := form.values(models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &task, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Task saved", "color": "success"})

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.DeleteTask(&task)); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(tx context.Context) error {
		if err := actions.ContinueAfterTask(tx, &task); err != nil {
			return err
		}
		return model.Delete(tx, &task)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": fmt.Sprintf("Task deleted: %s", task.Title), "color": "neutral"})

	return web.Back()
}
