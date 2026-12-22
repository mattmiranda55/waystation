package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheTaskListSplitsTasksByDay(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	client.TravelTo(monday)
	manager := client.Create(factories.User.State(factories.Manager))
	rep := client.Create(factories.User, func(user *models.User) {
		user.Timezone = "America/New_York"
		user.ManagerID = &manager.ID
	})
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)), func(contact *models.Contact) {
		contact.Name = new("Dana Kim")
	})
	task := func(title string, due *time.Time, states ...func(*models.Task)) {
		client.Create(factories.Task.For("assignee", rep), append([]func(*models.Task){func(task *models.Task) {
			task.Title, task.DueAt, task.ContactID = title, due, &contact.ID
		}}, states...)...)
	}
	// Monday 10:00 UTC is 05:00 in New York, so 03:00 UTC Monday was still Sunday there.
	task("Sunday call", new(monday.Add(-7*time.Hour)))
	task("Monday call", new(monday.Add(6*time.Hour)))
	task("Tuesday call", new(monday.Add(20*time.Hour)))
	task("Someday", nil)
	task("Done", new(monday), func(task *models.Task) { task.CompletedAt = new(monday) })
	client.Create(factories.Task, func(task *models.Task) { task.DueAt = new(monday) })

	client.ActingAs(&rep).Get("/tasks").
		AssertProp("counts", map[string]any{"overdue": 1, "today": 1, "upcoming": 2, "completed": 1}).
		AssertProp("tasks.data.0.title", "Monday call").
		AssertProp("tasks.data.0.contact.name", "Dana Kim").
		AssertProp("canViewTeam", false)
	client.ActingAs(&rep).Get("/tasks?view=upcoming").
		AssertProp("tasks.data.0.title", "Tuesday call").
		AssertProp("tasks.data.1.title", "Someday")
	client.ActingAs(&rep).Get("/tasks?team=true").AssertProp("tasks.total", 1)

	client.ActingAs(&manager).Get("/tasks?team=true").
		AssertProp("canViewTeam", true).
		AssertProp("counts.overdue", 0).
		AssertProp("counts.today", 2)

	res := client.ActingAs(&rep).Get("/tasks/export" + exportQuery(url.Values{"view": {"overdue"}}, "title", "contact", "due_at")).AssertOK()
	if want := "Task,Contact,Due\nSunday call,Dana Kim,2026-12-13 22:00\n"; res.Body != want {
		t.Errorf("the export is:\n%s\nwant:\n%s", res.Body, want)
	}
}

func TestTasksAreAddedForTheContactsOwner(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	client.TravelTo(monday)
	user := client.Create(factories.User, func(user *models.User) { user.Timezone = "America/New_York" })
	owner := client.Create(factories.User, func(user *models.User) { user.Name = "Ria Patel" })
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(owner)))

	client.ActingAs(&user).Get("/tasks?new=1&contact="+itoa(contact.ID)).
		AssertProp("newFor", contact.ID).
		AssertProp("contactOptions.0.owner", "Ria Patel")

	client.ActingAs(&user).Post("/tasks", url.Values{"title": {"  "}, "type": {"call"}, "contact_id": {itoa(contact.ID)}, "due_date": {"2026-12-15"}, "due_time": {"09:30"}}).
		AssertInvalid("title")
	client.ActingAs(&user).Post("/tasks", url.Values{
		"title": {"Call about the renewal"}, "type": {"call"}, "contact_id": {itoa(contact.ID)},
		"due_date": {"2026-12-15"}, "due_time": {"09:30"}, "note": {""},
	}).AssertFlash("toast.title", "Task added for Ria Patel")

	task, err := model.Query[models.Task]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if task.AssigneeID != owner.ID || !task.DueAt.Equal(time.Date(2026, 12, 15, 14, 30, 0, 0, time.UTC)) || task.Note != nil {
		t.Errorf("the task is %+v due %s", task, task.DueAt)
	}

	client.ActingAs(&user).Patch("/tasks/"+itoa(task.ID), url.Values{
		"title": {"Call about the renewal"}, "type": {"call"}, "contact_id": {itoa(contact.ID)},
		"due_date": {"2026-12-16"}, "due_time": {"09:30"},
	}).AssertForbidden()
	client.ActingAs(&owner).Patch("/tasks/"+itoa(task.ID), url.Values{
		"title": {"Call about the renewal"}, "type": {"email"}, "contact_id": {itoa(contact.ID)},
		"due_date": {"2026-12-16"}, "due_time": {"09:30"},
	}).AssertFlash("toast.title", "Task saved")
	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "type": "email"})

	client.ActingAs(&owner).Delete("/tasks/" + itoa(task.ID))
	client.AssertDatabaseCount("tasks", 0)
}

func TestDeletingASequenceTaskMovesTheEnrollmentOn(t *testing.T) {
	client, _ := sendingClient(t)
	rep, _ := repWithMailbox(t, client, monday.Add(24*time.Hour))
	sequence := sendingSequence(t, client, rep,
		models.SequenceStep{Type: models.TaskStep, TaskType: models.CallTask, Title: "Call them"},
		models.SequenceStep{Type: models.TaskStep, TaskType: models.TodoTask, Title: "Send the deck"},
	)
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(rep)))
	enrollment := advance(t, client, enroll(t, client, sequence, contact))
	task, err := model.Find[models.Task](client.Context(), *enrollment.TaskID)
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&rep).Get("/tasks").
		AssertProp("tasks.data.0.sequence", map[string]any{"id": sequence.ID, "name": "Trial follow-up", "step": 1, "steps": 2})
	client.ActingAs(&rep).Get("/contacts/"+itoa(contact.ID)).
		AssertProp("suppression", nil).
		AssertProp("enrollments.0.status", "active").
		AssertProp("enrollments.0.step", 2).
		AssertProp("enrollments.0.steps", 2).
		AssertProp("tasks.0.sequence.name", "Trial follow-up").
		AssertProp("sequences.0.name", "Trial follow-up")

	client.ActingAs(&rep).Delete("/tasks/" + itoa(task.ID))
	client.AssertDatabaseHas("enrollments", db.Values{"id": enrollment.ID, "task_id": nil})
	advance(t, client, enrollment)
	client.AssertDatabaseHas("tasks", db.Values{"title": "Send the deck"})

	res := client.ActingAs(&rep).Get("/sequences/" + itoa(sequence.ID) + "/export" + exportQuery(nil, "email", "status", "current_step")).AssertOK()
	if want := "Email,Status,Step\n" + contact.Email + ",Active,2\n"; !strings.EqualFold(res.Body, want) {
		t.Errorf("the export is:\n%s\nwant:\n%s", res.Body, want)
	}
}

func TestTasksWithoutAContactCanBeRescheduled(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	task := client.Create(factories.Task, func(task *models.Task) { task.AssigneeID, task.ContactID = user.ID, nil })
	contact := client.Create(factories.Contact)
	linked := client.Create(factories.Task, func(task *models.Task) { task.AssigneeID, task.ContactID = user.ID, &contact.ID })
	changes := map[string]any{"type": "todo", "contact_id": nil, "title": "Tidy the pipeline", "due_date": "2026-12-28", "due_time": "10:00"}
	as := client.ActingAs(&user).From("/tasks")

	as.PatchJSON("/tasks/"+itoa(task.ID), changes).AssertFlash("toast.title", "Task saved")
	client.AssertDatabaseHas("tasks", db.Values{"id": task.ID, "title": "Tidy the pipeline", "contact_id": nil})
	as.PatchJSON("/tasks/"+itoa(linked.ID), changes).AssertInvalidMessage("contact_id", "Choose a contact.")
	as.PostJSON("/tasks", changes).AssertInvalidMessage("contact_id", "Choose a contact.")
}
