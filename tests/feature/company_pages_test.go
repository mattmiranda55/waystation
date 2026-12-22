package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheCompanyListCountsContacts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	busy := client.Create(factories.Company, func(company *models.Company) { company.Name = "Contoso" })
	client.Create(factories.Company, func(company *models.Company) { company.Name = "Fabrikam" })
	client.Create(factories.Contact.State(factories.AtCompany(busy)))
	client.Create(factories.Contact.State(factories.AtCompany(busy)))

	as := client.ActingAs(&user)

	as.Get("/companies?sort=-contacts_count").
		AssertOK().
		AssertInertia("Companies/Index").
		AssertProp("companies.total", 2).
		AssertProp("companies.data.0.name", "Contoso").
		AssertProp("companies.data.0.contacts_count", 2).
		AssertProp("companies.data.1.contacts_count", 0)

	as.Get("/companies?search=fabri").
		AssertProp("companies.total", 1).
		AssertProp("companies.data.0.name", "Fabrikam")
}

func TestACompanyCanBeCreatedFromTheList(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	as := client.ActingAs(&user)

	res := as.Post("/companies", url.Values{"name": {"Litware"}, "domain": {"Litware.com"}})

	company, err := model.Query[models.Company]().WhereEq("domain", "litware.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(fmt.Sprintf("/companies/%d", company.ID))

	as.From("/companies").Post("/companies", url.Values{"name": {"Litware again"}, "domain": {"litware.com"}}).
		AssertRedirectBackWithErrors("domain")
}

func TestACompanyPageShowsItsOrgChart(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company)
	head := client.Create(factories.Contact.State(factories.AtCompany(company)), func(contact *models.Contact) {
		contact.Name = new("Marta Ruiz")
		contact.LifecycleStage = models.Customer
	})
	client.Create(factories.Contact.State(factories.AtCompany(company)), func(contact *models.Contact) {
		contact.Name = new("Peter Okafor")
		contact.ReportsToID = &head.ID
	})
	client.Create(factories.Contact)

	client.ActingAs(&user).Get(fmt.Sprintf("/companies/%d", company.ID)).
		AssertOK().
		AssertInertia("Companies/Show").
		AssertProp("company.contacts_count", 2).
		AssertProp("orgChart.0.name", "Marta Ruiz").
		AssertProp("orgChart.1.reports_to_id", head.ID).
		AssertProp("stageCounts", []map[string]any{{"stage": "subscriber", "count": 1}, {"stage": "customer", "count": 1}})
}

func TestOwnersEditAndDeleteTheirCompanies(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Entity, field.Key, field.Type = models.CompanyField, "seats", models.NumberField
	})
	client.Create(factories.Company, func(company *models.Company) { company.Domain = new("taken.com") })
	company := client.Create(factories.Company, func(company *models.Company) { company.OwnerID = &owner.ID })
	contact := client.Create(factories.Contact.State(factories.AtCompany(company)))
	page := fmt.Sprintf("/companies/%d", company.ID)

	client.ActingAs(&other).Get(page).AssertProp("can_edit", false)
	client.ActingAs(&other).PatchJSON(page, map[string]any{"name": "Mine now"}).AssertForbidden()
	client.ActingAs(&other).Delete(page).AssertForbidden()

	as := client.ActingAs(&owner)
	as.Get(page).AssertProp("can_edit", true).AssertProp("fields.0.key", "seats").AssertProp("fields.0.value", nil)
	as.PatchJSON(page, map[string]any{"domain": "taken.com"}).AssertInvalid("domain")
	as.PatchJSON(page, map[string]any{"custom_fields": map[string]any{"seats": "lots"}}).AssertInvalid("custom_fields.seats")

	as.From(page).PatchJSON(page, map[string]any{
		"name": "Litware Group", "domain": "Litware.com", "owner_id": owner.ID, "custom_fields": map[string]any{"seats": 40},
	}).AssertRedirect(page)
	as.Get(page).
		AssertProp("company.name", "Litware Group").
		AssertProp("company.domain", "litware.com").
		AssertProp("fields.0.value", 40)

	as.Delete(page).AssertRedirect("/companies")
	client.AssertModelMissing(&company)
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID, "company_id": nil})
}

func TestCompanyAndContactPagesMarkSuppressedAddresses(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	company := client.Create(factories.Company)
	contact := client.Create(factories.Contact.State(factories.AtCompany(company)))
	if _, err := actions.Suppress(client.Context(), actions.NewSuppression{
		Email: contact.Email, Reason: models.Manual, SourceType: models.ManualSource,
	}); err != nil {
		t.Fatal(err)
	}

	as := client.ActingAs(&user)
	as.Get(fmt.Sprintf("/companies/%d", company.ID)).AssertProp("contacts.0.suppressed", true)
	as.Get("/contacts").AssertProp("contacts.data.0.suppressed", true)
}
