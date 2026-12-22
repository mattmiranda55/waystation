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

func TestContactsCanBeFiltered(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:read")
	company := client.Create(factories.Company)
	match := client.Create(factories.Contact.State(factories.AtCompany(company), factories.ContactOwnedBy(user)), func(contact *models.Contact) {
		contact.LifecycleStage = models.Customer
	})
	client.Create(factories.Contact.State(factories.AtCompany(company)))
	client.Create(factories.Contact.State(factories.ContactOwnedBy(user)))

	url := fmt.Sprintf("/api/v1/contacts?company_id=%d&owner_id=%d&lifecycle_stage=customer", company.ID, user.ID)
	client.WithToken(token).GetJSON(url).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", match.ID).
		AssertJSONPath("data.0.tags", []any{})
}

func TestContactsCanBeFoundByEmailAndTag(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:read")
	tag := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "Enterprise" })
	tagged := client.Create(factories.Contact.Attach("tags", tag), func(contact *models.Contact) {
		contact.Email = "Grace@Example.com"
		contact.NormalizedEmail = "grace@example.com"
	})
	client.Create(factories.Contact)

	client.WithToken(token).GetJSON("/api/v1/contacts?email=GRACE@example.com").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", tagged.ID)

	client.WithToken(token).GetJSON("/api/v1/contacts?tag=enterprise").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.tags.0.name", "Enterprise")
}

func TestAContactCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:write")
	company := client.Create(factories.Company)
	existing := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "EU" })

	res := client.WithToken(token).PostJSON("/api/v1/contacts", map[string]any{
		"email":           "Javier@Northwind.io",
		"name":            "Javier Alvarez",
		"company_id":      company.ID,
		"lifecycle_stage": "lead",
		"tags":            []string{"eu", "Enterprise", "enterprise"},
	}).
		AssertCreated().
		AssertJSONPath("data.email", "javier@northwind.io").
		AssertJSONPath("data.owner_id", user.ID).
		AssertJSONPath("data.lifecycle_stage", "lead").
		AssertJSONCount("data.tags", 2).
		AssertJSONPath("data.tags.0.id", existing.ID)

	contact, err := model.Query[models.Contact]().WhereEq("normalized_email", "javier@northwind.io").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertJSONPath("data.id", contact.ID)

	client.AssertDatabaseHas("lifecycle_changes", db.Values{"contact_id": contact.ID, "to_stage": "lead", "user_id": user.ID})
	client.AssertDatabaseCount("tags", 2)
}

func TestNewContactsDefaultToSubscribers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:write")

	client.WithToken(token).PostJSON("/api/v1/contacts", map[string]any{
		"email":    "nobody@example.com",
		"owner_id": nil,
	}).
		AssertCreated().
		AssertJSONPath("data.lifecycle_stage", "subscriber").
		AssertJSONPath("data.owner_id", nil)
}

func TestContactEmailsAreUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:write")
	client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email = "taken@example.com"
		contact.NormalizedEmail = "taken@example.com"
	})

	client.WithToken(token).PostJSON("/api/v1/contacts", map[string]any{"email": "taken@example.com"}).AssertInvalid("email")
	client.WithToken(token).PostJSON("/api/v1/contacts", map[string]any{"email": "Taken@Example.com"}).AssertInvalid("email")
	client.WithToken(token).PostJSON("/api/v1/contacts", map[string]any{"email": "not an email", "lifecycle_stage": "vip"}).
		AssertInvalid("email", "lifecycle_stage")
}

func TestAContactMustReportToSomeoneAtTheSameCompany(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:write")
	northwind := client.Create(factories.Company)
	other := client.Create(factories.Company)
	boss := client.Create(factories.Contact.State(factories.AtCompany(other)))

	client.WithToken(token).PostJSON("/api/v1/contacts", map[string]any{
		"email":         "new@northwind.io",
		"company_id":    northwind.ID,
		"reports_to_id": boss.ID,
	}).AssertInvalid("reports_to_id")
}

func TestReportingLinesCannotLoop(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	token := tests.Token(client, admin, "contacts:write")
	company := client.Create(factories.Company)
	at := factories.AtCompany(company)
	head := client.Create(factories.Contact.State(at), func(contact *models.Contact) { contact.Name = new("Ada Head") })
	lead := client.Create(factories.Contact.State(at), func(contact *models.Contact) { contact.ReportsToID = &head.ID })
	rep := client.Create(factories.Contact.State(at), func(contact *models.Contact) {
		contact.Name, contact.ReportsToID = new("Rae Rep"), &lead.ID
	})

	client.WithToken(token).PatchJSON("/api/v1/contacts/"+itoa(head.ID), map[string]any{"reports_to_id": rep.ID}).
		AssertInvalidMessage("reports_to_id", "Rae Rep already reports to this contact.")
	client.WithToken(token).PatchJSON("/api/v1/contacts/"+itoa(rep.ID), map[string]any{"reports_to_id": head.ID}).AssertOK()
}

func TestMovingAContactToAnotherCompanyUnlinksItsOrgChart(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Manager))
	token := tests.Token(client, user, "contacts:write")
	northwind := client.Create(factories.Company)
	other := client.Create(factories.Company)
	boss := client.Create(factories.Contact.State(factories.AtCompany(northwind)))
	contact := client.Create(factories.Contact.State(factories.AtCompany(northwind)), func(contact *models.Contact) {
		contact.ReportsToID = &boss.ID
	})
	report := client.Create(factories.Contact.State(factories.AtCompany(northwind)), func(c *models.Contact) {
		c.ReportsToID = &contact.ID
	})

	client.WithToken(token).PatchJSON(fmt.Sprintf("/api/v1/contacts/%d", contact.ID), map[string]any{
		"company_id": other.ID,
	}).
		AssertOK().
		AssertJSONPath("data.company_id", other.ID).
		AssertJSONPath("data.reports_to_id", nil)

	client.AssertDatabaseHas("contacts", db.Values{"id": report.ID, "reports_to_id": nil})
}

func TestChangingALifecycleStageIsRecorded(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:write")
	contact := client.Create(factories.Contact.State(factories.ContactOwnedBy(user)))

	client.WithToken(token).PatchJSON(fmt.Sprintf("/api/v1/contacts/%d", contact.ID), map[string]any{
		"lifecycle_stage": "mql",
		"tags":            []string{"Webinar"},
	}).
		AssertOK().
		AssertJSONPath("data.lifecycle_stage", "mql").
		AssertJSONPath("data.tags.0.name", "Webinar").
		AssertJSONPath("data.email", contact.Email)

	client.AssertDatabaseHas("lifecycle_changes", db.Values{
		"contact_id": contact.ID,
		"from_stage": "subscriber",
		"to_stage":   "mql",
	})
}

func TestMembersCanOnlyChangeTheirOwnContacts(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	contact := client.Create(factories.Contact)
	url := fmt.Sprintf("/api/v1/contacts/%d", contact.ID)

	client.WithToken(tests.Token(client, member)).PatchJSON(url, map[string]any{"name": "New"}).AssertForbidden()
	client.WithToken(tests.Token(client, member)).DeleteJSON(url).AssertForbidden()

	client.WithToken(tests.Token(client, admin)).DeleteJSON(url).AssertNoContent()
	client.AssertDatabaseMissing("contacts", db.Values{"id": contact.ID})
}

func TestWritingContactsNeedsTheWriteScope(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:read")

	client.WithToken(token).PostJSON("/api/v1/contacts", map[string]any{"email": "a@example.com"}).AssertForbidden()
}
