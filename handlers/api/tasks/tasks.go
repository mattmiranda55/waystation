package tasks

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/api"
)

type Filters struct {
	AssigneeID   *int64     `json:"assignee_id"`
	ContactID    *int64     `json:"contact_id"`
	Status       string     `json:"status"`
	UpdatedSince *time.Time `json:"updated_since"`
	Limit        int        `json:"limit"`
}

func (f *Filters) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.In("open", "completed")),
		rule.Field(&f.Limit, rule.Between(1, 100)),
	)
}

type NewTask struct {
	AssigneeID  validation.Sometimes[int64] `json:"assignee_id"`
	ContactID   *int64                      `json:"contact_id"`
	Type        models.TaskType             `json:"type"`
	Title       string                      `json:"title"`
	Note        *string                     `json:"note"`
	DueAt       *time.Time                  `json:"due_at"`
	CompletedAt *time.Time                  `json:"completed_at"`
}

func (f *NewTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AssigneeID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.ContactID, model.Exists[models.Contact]()),
		rule.Field(&f.Type, rule.In(models.TaskTypes...)),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Note, rule.Max(65535)),
	)
}

type TaskChanges struct {
	AssigneeID  validation.Sometimes[int64]           `json:"assignee_id"`
	ContactID   validation.Sometimes[*int64]          `json:"contact_id"`
	Type        validation.Sometimes[models.TaskType] `json:"type"`
	Title       validation.Sometimes[string]          `json:"title"`
	Note        validation.Sometimes[*string]         `json:"note"`
	DueAt       validation.Sometimes[*time.Time]      `json:"due_at"`
	CompletedAt validation.Sometimes[*time.Time]      `json:"completed_at"`
}

func (f *TaskChanges) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AssigneeID, rule.Required, model.Exists[models.User]()),
		rule.Field(&f.ContactID, model.Exists[models.Contact]()),
		rule.Field(&f.Type, rule.Required, rule.In(models.TaskTypes...)),
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Note, rule.Max(65535)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Task]()
	if filters.AssigneeID != nil {
		query = query.WhereEq("assignee_id", *filters.AssigneeID)
	}
	if filters.ContactID != nil {
		query = query.WhereEq("contact_id", *filters.ContactID)
	}
	switch filters.Status {
	case "open":
		query = query.WhereNull("completed_at")
	case "completed":
		query = query.WhereNotNull("completed_at")
	}
	if filters.UpdatedSince != nil {
		query = query.WhereGe("updated_at", *filters.UpdatedSince)
	}

	tasks, err := query.OrderBy("id").CursorPaginate(r, api.Page(r, filters.Limit))
	if err != nil {
		return web.Fail(err)
	}

	return api.List(tasks)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTask]()
	if err != nil {
		return web.Fail(err)
	}

	assigneeID := models.CurrentUser(r).ID
	if form.AssigneeID.Present {
		assigneeID = form.AssigneeID.Value
	}
	if err := actions.CheckActiveUser(r, "assignee_id", &assigneeID, nil); err != nil {
		return web.Fail(err)
	}

	task := models.Task{
		AssigneeID:  assigneeID,
		ContactID:   form.ContactID,
		Type:        form.Type,
		Title:       form.Title,
		Note:        form.Note,
		DueAt:       form.DueAt,
		CompletedAt: form.CompletedAt,
	}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}

	return api.Created(task)
}

func Show(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	return api.Item(task)
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateTask(&task)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TaskChanges]()
	if err != nil {
		return web.Fail(err)
	}

	if assigneeID, sent := form.AssigneeID.Get(); sent {
		if err := actions.CheckActiveUser(r, "assignee_id", &assigneeID, &task.AssigneeID); err != nil {
			return web.Fail(err)
		}
	}

	err = model.Update(r, &task, db.Values{
		"assignee_id":  form.AssigneeID,
		"contact_id":   form.ContactID,
		"type":         form.Type,
		"title":        form.Title,
		"note":         form.Note,
		"due_at":       form.DueAt,
		"completed_at": form.CompletedAt,
	})
	if err != nil {
		return web.Fail(err)
	}
	if task.CompletedAt != nil {
		if err := actions.ContinueAfterTask(r, &task); err != nil {
			return web.Fail(err)
		}
	}

	return api.Item(task)
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteTask(&task)); err != nil {
		return web.Fail(err)
	}

	if err := actions.ContinueAfterTask(r, &task); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
