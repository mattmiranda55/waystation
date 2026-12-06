package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestListingCompaniesNeedsTheReadScope(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:read")

	client.WithToken(token).GetJSON("/api/v1/companies").AssertForbidden()
}

func TestCompaniesAreListedOnePageAtATime(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "companies:read")
	created := client.CreateMany(3, factories.Company)

	first := client.WithToken(token).GetJSON("/api/v1/companies?limit=2").
		AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONPath("data.0.id", created[0].ID).
		AssertJSONPath("per_page", 2)

	client.WithToken(token).GetJSON("/api/v1/companies?limit=2&cursor="+tests.NextCursor(t, first)).
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", created[2].ID).
		AssertJSONPath("next_cursor", nil)
}

func TestCompaniesCanBeFilteredByDomain(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "companies:read")
	acme := client.Create(factories.Company, func(company *models.Company) {
		company.Domain = new("acme.com")
	})
	client.Create(factories.Company)

	client.WithToken(token).GetJSON("/api/v1/companies?domain=ACME.com").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", acme.ID)
}

func TestACompanyCanBeCreated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "companies:write")
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Entity = models.CompanyField
		field.Key = "employees"
		field.Type = models.NumberField
	})

	client.WithToken(token).PostJSON("/api/v1/companies", map[string]any{
		"name":          "Northwind",
		"domain":        "Northwind.io",
		"owner_id":      user.ID,
		"custom_fields": map[string]any{"employees": 1200},
	}).
		AssertCreated().
		AssertJSONPath("data.name", "Northwind").
		AssertJSONPath("data.domain", "northwind.io").
		AssertJSONPath("data.custom_fields.employees", 1200)

	client.AssertDatabaseHas("companies", db.Values{"name": "Northwind", "domain": "northwind.io", "owner_id": user.ID})
}

func TestCreatingACompanyValidatesItsFields(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "companies:write")
	client.Create(factories.Company, func(company *models.Company) {
		company.Domain = new("taken.com")
	})

	client.WithToken(token).PostJSON("/api/v1/companies", map[string]any{
		"domain": "taken.com",
	}).AssertInvalid("name", "domain")

	client.WithToken(token).PostJSON("/api/v1/companies", map[string]any{
		"name":   "Acme",
		"domain": "not a domain",
	}).AssertInvalid("domain")

	client.WithToken(token).PostJSON("/api/v1/companies", map[string]any{
		"name":   "Acme",
		"domain": "Taken.com",
	}).AssertInvalid("domain")
}

func TestUnknownCustomFieldsAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "companies:write")
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Entity = models.CompanyField
		field.Key = "plan"
		field.Type = models.DropdownField
		field.Options = new(db.NewJSON([]string{"Free", "Enterprise"}))
	})

	client.WithToken(token).PostJSON("/api/v1/companies", map[string]any{
		"name":          "Acme",
		"custom_fields": map[string]any{"plan": "Gold", "industry": "Retail"},
	}).AssertInvalid("custom_fields.plan", "custom_fields.industry")

	client.AssertDatabaseCount("companies", 0)
}

func TestACompanyCanBeShown(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "companies:read")
	company := client.Create(factories.Company)

	client.WithToken(token).GetJSON(fmt.Sprintf("/api/v1/companies/%d", company.ID)).
		AssertOK().
		AssertJSONPath("data.id", company.ID)

	client.WithToken(token).GetJSON("/api/v1/companies/999999").AssertNotFound()
}

func TestOwnersCanUpdateTheirCompanies(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "companies:write")
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Entity = models.CompanyField
		field.Key = "industry"
	})
	company := client.Create(factories.Company.State(factories.OwnedBy(user)), func(company *models.Company) {
		company.CustomFields = db.NewJSON(map[string]any{"industry": "Logistics"})
	})

	client.WithToken(token).PatchJSON(fmt.Sprintf("/api/v1/companies/%d", company.ID), map[string]any{
		"name":          "Northwind Traders",
		"custom_fields": map[string]any{"industry": nil},
	}).
		AssertOK().
		AssertJSONPath("data.name", "Northwind Traders").
		AssertJSONPath("data.domain", *company.Domain).
		AssertJSONMissingPath("data.custom_fields.industry")
}

func TestMembersCantUpdateCompaniesTheyDontOwn(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	manager := client.Create(factories.User.State(factories.Manager))
	company := client.Create(factories.Company)
	url := fmt.Sprintf("/api/v1/companies/%d", company.ID)

	client.WithToken(tests.Token(client, member)).PatchJSON(url, map[string]any{"name": "Renamed"}).AssertForbidden()
	client.WithToken(tests.Token(client, member)).DeleteJSON(url).AssertForbidden()

	client.WithToken(tests.Token(client, manager)).PatchJSON(url, map[string]any{"name": "Renamed"}).AssertOK()
}

func TestACompanyCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	token := tests.Token(client, admin, "companies:write")
	company := client.Create(factories.Company)

	client.WithToken(token).DeleteJSON(fmt.Sprintf("/api/v1/companies/%d", company.ID)).AssertNoContent()

	client.AssertDatabaseMissing("companies", db.Values{"id": company.ID})
}
