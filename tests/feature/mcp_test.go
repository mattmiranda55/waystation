package feature_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func mcpCall(client *laraveltest.Client, token, method string, params any) *webtest.Response {
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if err != nil {
		panic(err)
	}

	return client.WithToken(token).
		WithHeader("Accept", "application/json, text/event-stream").
		PostBody("/api/v1/mcp", "application/json", body)
}

func mcpTool(client *laraveltest.Client, token, name string, arguments map[string]any) *webtest.Response {
	return mcpCall(client, token, "tools/call", map[string]any{"name": name, "arguments": arguments})
}

func TestTheMCPServerNeedsAToken(t *testing.T) {
	client := tests.New(t)

	mcpCall(client, "wst_unknown", "tools/list", map[string]any{}).AssertUnauthorized()
}

func TestTheMCPServerListsAToolForEachAPIOperationExceptDeletes(t *testing.T) {
	client := tests.New(t)
	token := tests.Token(client, client.Create(factories.User))

	res := mcpCall(client, token, "tools/list", map[string]any{}).AssertOK()

	var body struct {
		Result struct {
			Tools []struct {
				Name        string `json:"name"`
				Description string `json:"description"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(res.Body), &body); err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, tool := range body.Result.Tools {
		names = append(names, tool.Name)
		if tool.Name == "create_contact" && !strings.Contains(tool.Description, "contacts:write") {
			t.Errorf("create_contact's description doesn't name its scope: %q", tool.Description)
		}
	}
	for _, want := range []string{"list_contacts", "get_contact", "create_contact", "update_contact", "create_contact_note", "list_tasks", "get_me", "list_lists", "list_contacts_on_list", "get_broadcast", "get_sequence", "get_email_report"} {
		if !slices.Contains(names, want) {
			t.Errorf("tools/list is missing %s, got %v", want, names)
		}
	}
	for _, name := range names {
		if strings.HasPrefix(name, "delete_") {
			t.Errorf("tools/list has %s, but the MCP server doesn't delete records", name)
		}
	}
}

func TestAnMCPToolActsAsTheTokensUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:write")

	mcpTool(client, token, "create_contact", map[string]any{
		"email": "dana@northwind.io",
		"name":  "Dana Ruiz",
		"tags":  []string{"Conference"},
	}).
		AssertOK().
		AssertJSONMissingPath("result.isError")

	contact, err := model.Query[models.Contact]().WhereEq("email", "dana@northwind.io").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if contact.OwnerID == nil || *contact.OwnerID != user.ID {
		t.Errorf("the contact's owner is %v, want %d", contact.OwnerID, user.ID)
	}

	mcpTool(client, token, "update_contact", map[string]any{
		"contact":   contact.ID,
		"job_title": "Head of IT",
	}).
		AssertOK().
		AssertJSONMissingPath("result.isError")

	contact, err = model.Query[models.Contact]().Find(client.Context(), contact.ID)
	if err != nil {
		t.Fatal(err)
	}
	if contact.JobTitle == nil || *contact.JobTitle != "Head of IT" {
		t.Errorf("the job title is %v, want Head of IT", contact.JobTitle)
	}
}

func TestMCPToolsFollowTheAPIsScopesAndValidation(t *testing.T) {
	client := tests.New(t)
	token := tests.Token(client, client.Create(factories.User), "contacts:read")
	contact := client.Create(factories.Contact)

	mcpTool(client, token, "get_contact", map[string]any{"contact": contact.ID}).
		AssertOK().
		AssertJSONMissingPath("result.isError")

	res := mcpTool(client, token, "create_contact", map[string]any{"email": "dana@northwind.io"}).
		AssertOK().
		AssertJSONPath("result.isError", true)
	if !strings.Contains(res.Body, "contacts:write") {
		t.Errorf("the error doesn't name the missing scope: %s", res.Body)
	}

	writer := tests.Token(client, client.Create(factories.User), "contacts:write")
	res = mcpTool(client, writer, "create_contact", map[string]any{"email": "not an email"}).
		AssertOK().
		AssertJSONPath("result.isError", true)
	if !strings.Contains(res.Body, "email") {
		t.Errorf("the error doesn't mention the invalid field: %s", res.Body)
	}

	mcpTool(client, token, "get_contact", map[string]any{}).
		AssertOK().
		AssertJSONPath("result.isError", true)

	mcpTool(client, token, "get_contact", map[string]any{"contact": fmt.Sprint(contact.ID), "colour": "red"}).
		AssertOK().
		AssertJSONPath("result.isError", true)
}
