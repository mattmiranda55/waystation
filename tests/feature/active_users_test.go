package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestWorkOnlyGoesToActiveUsers(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	gone := client.Create(factories.User.State(factories.Deactivated))
	token := tests.Token(client, admin)
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(gone)))
	company := client.Create(factories.Company)
	task := client.Create(factories.Task)
	api := client.WithToken(token)
	const message = "Choose an active user."

	api.PostJSON("/api/v1/contacts", map[string]any{"email": "new@example.com", "owner_id": gone.ID}).AssertInvalidMessage("owner_id", message)
	api.PostJSON("/api/v1/companies", map[string]any{"name": "Acme", "owner_id": gone.ID}).AssertInvalidMessage("owner_id", message)
	api.PatchJSON("/api/v1/companies/"+itoa(company.ID), map[string]any{"owner_id": gone.ID}).AssertInvalidMessage("owner_id", message)
	api.PostJSON("/api/v1/tasks", map[string]any{"type": "todo", "title": "Call", "assignee_id": gone.ID}).AssertInvalidMessage("assignee_id", message)
	api.PatchJSON("/api/v1/tasks/"+itoa(task.ID), map[string]any{"assignee_id": gone.ID}).AssertInvalidMessage("assignee_id", message)

	api.PatchJSON("/api/v1/contacts/"+itoa(contact.ID), map[string]any{"owner_id": gone.ID, "job_title": "CTO"}).AssertOK()
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "job_title": "CTO"})
}

func TestNewCompaniesBelongToWhoeverAddsThem(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)

	client.ActingAs(&member).Post("/companies", url.Values{"name": {"Acme"}})
	client.AssertDatabaseHas("companies", db.Values{"name": "Acme", "owner_id": member.ID})
	client.WithToken(tests.Token(client, member, "companies:write")).
		PostJSON("/api/v1/companies", map[string]any{"name": "Unowned", "owner_id": nil}).
		AssertCreated().
		AssertJSONPath("data.owner_id", nil)
}

func TestUsersCanBeFilteredByAnyRole(t *testing.T) {
	client := tests.New(t)
	marketer := client.Create(factories.User.State(factories.Marketing))

	client.WithToken(tests.Token(client, marketer)).GetJSON("/api/v1/users?role=marketing").
		AssertOK().
		AssertJSONPath("data.0.id", marketer.ID)
}

func TestAnOwnerWhoIsNoLongerAManagerCanStopSharing(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	member := client.Create(factories.User)
	dashboard := models.Dashboard{OwnerID: member.ID, Name: "Team weekly", Sharing: models.SharedWithTeam, TeamID: &member.ID}
	client.Create(factories.User, func(user *models.User) { user.ManagerID = &member.ID })
	if err := model.Create(client.Context(), &dashboard); err != nil {
		t.Fatal(err)
	}
	path := "/dashboards/" + itoa(dashboard.ID)
	as := client.ActingAs(&member).From(path)

	as.PutJSON(path+"/sharing", map[string]any{"sharing": "everyone"}).AssertInvalid("sharing")
	as.PutJSON(path+"/sharing", map[string]any{"sharing": "private"}).AssertFlash("toast.title", "Sharing saved")
	as.PutJSON(path+"/sharing", map[string]any{"sharing": "team", "team_id": member.ID}).AssertForbidden()
}
