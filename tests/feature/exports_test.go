package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/date"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func exportQuery(values url.Values, columns ...string) string {
	if values == nil {
		values = url.Values{}
	}
	for _, column := range columns {
		values.Add("columns[]", column)
	}

	return "?" + values.Encode()
}

func TestContactsExportUsesTheFiltersAndChosenColumns(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key, field.Label, field.Type = "employees", "Employees", models.NumberField
	})
	company := client.Create(factories.Company, func(company *models.Company) { company.Name = "Fabrikam" })
	client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail = "ana@fabrikam.com", "ana@fabrikam.com"
		contact.Name = new("=HYPERLINK(\"x\")")
		contact.CompanyID = &company.ID
		contact.LifecycleStage = models.Customer
		contact.CustomFields.V = map[string]any{"employees": float64(1200)}
	})
	leo := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail = "leo@fabrikam.com", "leo@fabrikam.com"
		contact.Name = nil
		contact.LifecycleStage = models.Customer
	})
	client.Create(factories.Contact, func(contact *models.Contact) { contact.LifecycleStage = models.Lead })
	as := client.ActingAs(&user)

	res := as.Get("/contacts/export" + exportQuery(url.Values{"stage": {"customer"}}, "email", "name", "company", "employees")).AssertOK()
	if !strings.Contains(res.Header.Get("Content-Disposition"), "contacts-"+date.Now(client.Context()).Format("2006-01-02")+".csv") {
		t.Errorf("the download is named %q", res.Header.Get("Content-Disposition"))
	}
	want := "Email,Name,Company,Employees\n" +
		"ana@fabrikam.com,\"'=HYPERLINK(\"\"x\"\")\",Fabrikam,1200\n" +
		"leo@fabrikam.com,,,\n"
	if res.Body != want {
		t.Errorf("the export is:\n%s\nwant:\n%s", res.Body, want)
	}

	selected := url.Values{"ids[]": {itoa(leo.ID)}}
	body := as.Get("/contacts/export" + exportQuery(selected, "email")).AssertOK().Body
	if body != "Email\nleo@fabrikam.com\n" {
		t.Errorf("the selected export is:\n%s", body)
	}

	as.From("/contacts").Get("/contacts/export" + exportQuery(nil, "email", "shoe_size")).AssertInvalid("columns")
	as.From("/contacts").Get("/contacts/export").AssertInvalid("columns")
}

func TestListBroadcastAndSuppressionExports(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Admin))
	list := client.Create(factories.List, func(list *models.List) { list.Name, list.OwnerID = "Trade show leads", user.ID })
	contact := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail = "dana@contoso.com", "dana@contoso.com"
	})
	if _, err := actions.AddToList(client.Context(), &list, []int64{contact.ID}, &user); err != nil {
		t.Fatal(err)
	}
	for _, input := range []actions.NewSuppression{
		{Email: "gone@contoso.com", Reason: models.HardBounce, SourceType: models.DeliverySource, Detail: new("550 no such user")},
		{Email: "quit@contoso.com", Reason: models.Unsubscribed, SourceType: models.UnsubscribeSource},
	} {
		if _, err := actions.Suppress(client.Context(), input); err != nil {
			t.Fatal(err)
		}
	}
	as := client.ActingAs(&user)

	res := as.Get("/lists/" + itoa(list.ID) + "/export" + exportQuery(nil, "email", "joined_at")).AssertOK()
	if !strings.Contains(res.Header.Get("Content-Disposition"), "trade-show-leads-") ||
		!strings.HasPrefix(res.Body, "Email,Joined list\ndana@contoso.com,20") {
		t.Errorf("the list export is %q:\n%s", res.Header.Get("Content-Disposition"), res.Body)
	}

	body := as.Get("/suppressions/export" + exportQuery(url.Values{"reasons[]": {"hard_bounce"}}, "email", "reason", "source", "detail")).AssertOK().Body
	if body != "Email,Reason,Source,Bounce or complaint detail\ngone@contoso.com,Hard bounce,Delivery report,550 no such user\n" {
		t.Errorf("the suppression export is:\n%s", body)
	}

	broadcast, recipients := startedBroadcast(t, client, []models.Contact{contact})
	recipient := recipients[0]
	body = as.Get("/broadcasts/" + itoa(broadcast.ID) + "/export" + exportQuery(nil, "email", "status", "clicks")).AssertOK().Body
	if !strings.HasPrefix(body, "Email,Status,Clicks\n"+recipient.Email+",") {
		t.Errorf("the recipient export is:\n%s", body)
	}
}
