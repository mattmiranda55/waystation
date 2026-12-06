package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOpenTasksCanBeListedForAnAssignee(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "tasks:read")
	open := client.Create(factories.Task.For("assignee", user))
	client.Create(factories.Task.For("assignee", user).State(factories.Completed))
	client.Create(factories.Task)

	client.WithToken(token).GetJSON(fmt.Sprintf("/api/v1/tasks?assignee_id=%d&status=open", user.ID)).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", open.ID)
}

func TestATaskCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "tasks:write")
	contact := client.Create(factories.Contact)

	client.WithToken(token).PostJSON("/api/v1/tasks", map[string]any{
		"contact_id": contact.ID,
		"type":       "call",
		"title":      "Call to book the demo",
		"due_at":     "2026-12-10T15:00:00Z",
	}).
		AssertCreated().
		AssertJSONPath("data.assignee_id", user.ID).
		AssertJSONPath("data.type", "call").
		AssertJSONPath("data.completed_at", nil)

	client.AssertDatabaseHas("tasks", db.Values{"title": "Call to book the demo", "contact_id": contact.ID})

	client.WithToken(token).PostJSON("/api/v1/tasks", map[string]any{"type": "meeting"}).
		AssertInvalid("title", "type")
}

func TestTheAssigneeCanCompleteATask(t *testing.T) {
	client := tests.New(t)
	assignee := client.Create(factories.User)
	other := client.Create(factories.User)
	task := client.Create(factories.Task.For("assignee", assignee))
	url := fmt.Sprintf("/api/v1/tasks/%d", task.ID)

	client.WithToken(tests.Token(client, other)).PatchJSON(url, map[string]any{"completed_at": "2026-12-06T10:00:00Z"}).
		AssertForbidden()

	client.WithToken(tests.Token(client, assignee)).PatchJSON(url, map[string]any{"completed_at": "2026-12-06T10:00:00Z"}).
		AssertOK().
		AssertJSONPath("data.title", task.Title)

	stored, err := model.Find[models.Task](client.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.CompletedAt == nil {
		t.Error("expected the task to be completed")
	}
}

func TestReadingTasksNeedsTheReadScope(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithToken(tests.Token(client, user, "tasks:write")).GetJSON("/api/v1/tasks").AssertForbidden()
}
