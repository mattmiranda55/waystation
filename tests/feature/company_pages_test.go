package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/model"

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
