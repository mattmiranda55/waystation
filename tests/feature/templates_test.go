package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPeopleCreateAndEditTemplates(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)

	as.Get("/templates/create").AssertProp("template.id", nil).AssertProp("testRecipients", []any{user.Email})

	as.Post("/templates", url.Values{
		"name":    {"Newsletter"},
		"subject": {"News for {{company.name}}"},
		"html":    {"<p>Hi {{contact.first_name}}</p>"},
	}).AssertRedirectContains("/templates/").AssertFlash("toast.title", "Template saved")

	template, err := model.Query[models.Template]().WhereEq("name", "Newsletter").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *template.UpdatedByID != user.ID || template.Text != "" {
		t.Errorf("the template is %+v", template)
	}

	path := "/templates/" + itoa(template.ID)
	as.Patch(path, url.Values{"name": {"Newsletter"}, "html": {"Hi {{contact.nickname}}"}}).
		AssertInvalidMessage("html", "{{contact.nickname}} isn't a merge field. Pick one from Insert merge field.")
	as.Patch(path, url.Values{"name": {""}}).AssertInvalidMessage("name", "Give the template a name.")
	as.Patch(path, url.Values{"name": {"Newsletter"}, "html": {"{{#matches}}Hi"}}).
		AssertInvalidMessage("html", "Close {{#matches}} with {{/matches}}.")
	as.Patch(path, url.Values{"name": {"Newsletter"}, "html": {"{{#matches}}{{#default}}Hi{{/default}}{{/matches}}"}}).
		AssertInvalidMessage("html", "Close {{#matches}} before starting {{#default}}.")
	as.Patch(path, url.Values{"name": {"Newsletter"}, "text": {"Hi{{/default}}"}}).
		AssertInvalidMessage("html", "In the plain-text version: {{/default}} has no {{#default}} before it.")

	as.Post(path+"/duplicate", nil).AssertFlash("toast.title", "Created Copy of Newsletter")
	as.Get("/templates").AssertProp("templates.0.name", "Copy of Newsletter").AssertProp("templates.1.has_text_part", false)

	as.Delete(path).AssertRedirect("/templates").AssertFlash("toast.title", "Deleted Newsletter")
}

func TestTestSendsUseSampleData(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Marketing))
	company := client.Create(factories.Company, func(company *models.Company) { company.Name = "Contoso" })
	client.Create(factories.Contact.State(factories.AtCompany(company)), func(contact *models.Contact) {
		contact.Name = new("Dana Kim")
	})
	as := client.ActingAs(&user)

	as.Post("/template-test", url.Values{
		"recipients[]": {"a@example.com", "b@example.com"},
		"subject":      {"News for {{company.name}}"},
		"html":         {"<p>Hi {{contact.first_name}}</p>"},
		"text":         {"Hi {{contact.first_name}}"},
	}).AssertFlash("toast.title", "Test sent to 2 addresses")

	emails.AssertQueuedTimes[mail.Message](2)
	emails.AssertQueued(func(_ mail.Message, email mail.QueuedEmail) bool {
		return email.HasTo("a@example.com") &&
			email.Subject == "[Test] News for Contoso" &&
			strings.Contains(email.HTML, "Hi Dana") &&
			email.Text == "Hi Dana"
	})

	as.Post("/template-test", url.Values{"recipients[]": {"nope"}}).
		AssertInvalidMessage("recipients.0", "Check the address at position 1.")
	saved, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&saved).Get("/templates/create").AssertProp("testRecipients", []any{"a@example.com", "b@example.com"})
}

func TestPastedSendyTagsBecomeMergeTags(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	if err := model.Create(client.Context(), &models.CustomField{
		Entity: models.ContactField, Key: "plan", Label: "Plan", Type: models.TextField,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/templates", url.Values{
		"name":    {"From Stripo"},
		"subject": {"News for [Name,fallback=you]"},
		"html": {`<p>Hi [Name,fallback=there], you're on [Plan,fallback=the free plan]. Footnote [1].</p>` +
			`<webversion>View online</webversion> <unsubscribe>Leave</unsubscribe> &copy; [currentyear] [Email]`},
		"text": {"Hi [Name,fallback=]\nLeave: [unsubscribe]"},
	}).AssertRedirectContains("/templates/").AssertFlash("toast.title", "Template saved")

	client.AssertDatabaseHas("templates", db.Values{
		"name":    "From Stripo",
		"subject": "News for {{contact.first_name|you}}",
		"html": `<p>Hi {{contact.first_name|there}}, you're on {{contact.custom.plan|the free plan}}. Footnote [1].</p>` +
			`<a href="{{webversion_url}}">View online</a> <a href="{{unsubscribe_url}}">Leave</a> &copy; {{date.year}} {{contact.email}}`,
		"text": "Hi {{contact.first_name}}\nLeave: {{unsubscribe_url}}",
	})
}

func TestSectionsMustWrapWholeElements(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Marketing))
	as := client.ActingAs(&user)
	save := func(html string) *webtest.Response {
		return as.Post("/templates", url.Values{"name": {"Stripo"}, "html": {html}})
	}

	save("<table>\n<tr><td>{{#matches}}Thanks</td></tr>\n<tr><td>for three years{{/matches}}</td></tr></table>").
		AssertInvalidMessage("html", "The {{#matches}} section on line 2 cuts through the HTML. Move {{#matches}} and {{/matches}} so they wrap whole elements, such as a full table row.")
	save("<table>{{#default}}<tr><td>Getting started</td>{{/default}}</tr></table>").
		AssertInvalidMessage("html", "The {{#default}} section on line 1 cuts through the HTML. Move {{#default}} and {{/default}} so they wrap whole elements, such as a full table row.")

	save(`<table>{{#matches}}<tr><td><p>Thanks<br><img src="x.png"/><!-- </td> --></td></tr>{{/matches}}`+
		`<tr><td>{{#default}}<p>Getting started{{/default}}</td></tr></table>`).
		AssertFlash("toast.title", "Template saved")
}
