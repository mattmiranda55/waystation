package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAContactsNotesAreListedNewestFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:read")
	contact := client.Create(factories.Contact)
	older := client.Create(factories.Note.For("contact", contact))
	newer := client.Create(factories.Note.For("contact", contact))
	client.Create(factories.Note)

	client.WithToken(token).GetJSON(fmt.Sprintf("/api/v1/contacts/%d/notes", contact.ID)).
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.id", newer.ID).
		AssertJSONPath("data.1.id", older.ID)
}

func TestANoteCanBeAddedToAContact(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "notes:write")
	contact := client.Create(factories.Contact)

	client.WithToken(token).PostJSON(fmt.Sprintf("/api/v1/contacts/%d/notes", contact.ID), map[string]any{
		"body": "Asked for pricing on 120 seats.",
	}).
		AssertCreated().
		AssertJSONPath("data.contact_id", contact.ID).
		AssertJSONPath("data.user_id", user.ID)

	client.WithToken(token).PostJSON(fmt.Sprintf("/api/v1/contacts/%d/notes", contact.ID), map[string]any{}).
		AssertInvalid("body")

	client.WithToken(token).PostJSON("/api/v1/contacts/999999/notes", map[string]any{"body": "Hello"}).
		AssertNotFound()
}

func TestOnlyTheAuthorOrTheirManagerCanChangeANote(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User.State(factories.Manager))
	author := client.Create(factories.User, func(user *models.User) { user.ManagerID = &manager.ID })
	other := client.Create(factories.User)
	otherManager := client.Create(factories.User.State(factories.Manager))
	note := client.Create(factories.Note, func(note *models.Note) { note.UserID = &author.ID })
	url := fmt.Sprintf("/api/v1/notes/%d", note.ID)

	client.WithToken(tests.Token(client, other)).PatchJSON(url, map[string]any{"body": "Edited"}).AssertForbidden()

	client.WithToken(tests.Token(client, author)).PatchJSON(url, map[string]any{"body": "Edited"}).
		AssertOK().
		AssertJSONPath("data.body", "Edited")

	client.WithToken(tests.Token(client, otherManager)).DeleteJSON(url).AssertForbidden()
	client.WithToken(tests.Token(client, manager)).DeleteJSON(url).AssertNoContent()
	client.AssertDatabaseMissing("notes", db.Values{"id": note.ID})
}
