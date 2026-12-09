package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestOnlyAdminsCanOpenSettings(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	manager := client.Create(factories.User.State(factories.Manager))

	client.ActingAs(&manager).Get("/settings").AssertForbidden()
	client.ActingAs(&manager).Patch("/settings", url.Values{"organization_name": {"Mine now"}}).AssertForbidden()
}

func TestTheSettingsPageShowsSignInMethodsFromTheEnvironment(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PASSWORD_SIGN_IN": "false"}))
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).Get("/settings").
		AssertOK().
		AssertInertia("Settings/General").
		AssertProp("signIn.password.enabled", false).
		AssertProp("settings.free_mail_domains.0", "gmail.com")
}

func TestAdminsCanSaveGeneralSettings(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)

	as.From("/settings").Patch("/settings", url.Values{
		"organization_name":        {"Contoso"},
		"timezone":                 {"Europe/Berlin"},
		"auto_associate_companies": {"false"},
		"free_mail_domains[]":      {"Gmail.com", "gmail.com", "fastmail.com"},
		"track_opens":              {"true"},
		"track_clicks":             {"false"},
	}).AssertRedirect("/settings").AssertFlash("toast.title", "Settings saved")

	settings, err := models.CurrentSettings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if settings.OrganizationName != "Contoso" || settings.Timezone != "Europe/Berlin" || settings.AutoAssociateCompanies || settings.TrackClicks {
		t.Errorf("the settings are %+v", settings)
	}
	if got := settings.FreeMailDomains.V; len(got) != 2 || got[0] != "fastmail.com" || got[1] != "gmail.com" {
		t.Errorf("the skipped domains are %v", got)
	}

	as.From("/settings").Patch("/settings", url.Values{"organization_name": {"Contoso"}, "timezone": {"Mars/Base"}}).
		AssertRedirectBackWithErrors("timezone")
	as.From("/settings").Patch("/settings", url.Values{
		"organization_name":   {"Contoso"},
		"timezone":            {"UTC"},
		"free_mail_domains[]": {"not a domain"},
	}).AssertInvalidMessage("free_mail_domains.0", "Skipped domain #1 isn't a domain like example.com.")
}

func TestNewContactsJoinTheCompanyWithTheirEmailDomain(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	company := client.Create(factories.Company, func(company *models.Company) { company.Domain = new("northwind.io") })
	client.Create(factories.Company, func(company *models.Company) { company.Domain = new("gmail.com") })
	as := client.ActingAs(&user)

	as.Post("/contacts", url.Values{"email": {"ana@Northwind.io"}})
	as.Post("/contacts", url.Values{"email": {"ana@gmail.com"}})

	matched, err := model.Query[models.Contact]().WhereEq("normalized_email", "ana@northwind.io").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if matched.CompanyID == nil || *matched.CompanyID != company.ID {
		t.Errorf("the contact's company is %v, want %d", matched.CompanyID, company.ID)
	}

	free, err := model.Query[models.Contact]().WhereEq("normalized_email", "ana@gmail.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if free.CompanyID != nil {
		t.Errorf("a free-mail contact joined company %d", *free.CompanyID)
	}
}
