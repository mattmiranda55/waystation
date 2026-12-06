package feature_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnyTokenCanListUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	manager := client.Create(factories.User.State(factories.Manager))
	token := tests.Token(client, user, "contacts:read")

	client.WithToken(token).GetJSON("/api/v1/users?role=manager").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", manager.ID)

	client.WithToken(token).GetJSON(fmt.Sprintf("/api/v1/users/%d", user.ID)).
		AssertOK().
		AssertJSONPath("data.email", user.Email).
		AssertJSONMissingPath("data.password")
}

func TestTagsAndCustomFieldsCanBeListed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user)
	tag := client.Create(factories.Tag)
	field := client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Entity = models.CompanyField
	})
	client.Create(factories.CustomField)

	client.WithToken(token).GetJSON("/api/v1/tags").
		AssertOK().
		AssertJSONPath("data.0.name", tag.Name)

	client.WithToken(token).GetJSON("/api/v1/custom-fields?entity=company").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.key", field.Key)
}
