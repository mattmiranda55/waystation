package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func csvFile(content string) webtest.File {
	return webtest.File{Field: "file", Name: "trade-show.csv", Content: []byte(content)}
}

func TestAdminsImportContactsFromCSV(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	setUp(client)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key, field.Label, field.Type = "employees", "Employees", models.NumberField
	})
	existing := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail = "dana@contoso.com", "dana@contoso.com"
		contact.LifecycleStage = models.Lead
	})
	as := client.ActingAs(&admin)

	content := "\uFEFFEmail,First Name,Last Name,Company,Stage,Employees,Badge\n" +
		"Ana@Fabrikam.com,Ana,Costa,Fabrikam,customer,1200,yes\n" +
		"dana@contoso.com,Dana,Reyes,,MQL,,no\n" +
		",No,Email,,,,\n" +
		"not-an-email,Bad,Address,,,,\n" +
		"leo@fabrikam.com,Leo,,fabrikam,,lots,\n"
	mapping := `["email","first_name","last_name","company","lifecycle_stage","custom.employees","skip"]`

	as.From("/settings/imports").Upload("/settings/imports/csv", url.Values{
		"mapping":         {mapping},
		"update_existing": {"1"},
		"new_list":        {"Trade show"},
	}, csvFile(content)).AssertFlash("toast.title", "CSV file import started")

	imp, err := model.Query[models.Import]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if imp.Status != models.ImportCompletedSkipping || imp.Created != 2 || imp.Updated != 1 || imp.Skipped != 3 || imp.FilePath != nil {
		t.Errorf("the import is %+v", imp)
	}

	ana, err := model.Query[models.Contact]().With("company").WhereEq("normalized_email", "ana@fabrikam.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *ana.Name != "Ana Costa" || ana.LifecycleStage != models.Customer || ana.Company.Name != "Fabrikam" ||
		ana.CustomFields.V["employees"] != float64(1200) || *ana.OwnerID != admin.ID || *ana.Source != "CSV file import" {
		t.Errorf("Ana was imported as %+v", ana)
	}

	updated, err := model.Find[models.Contact](client.Context(), existing.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *updated.Name != "Dana Reyes" || updated.LifecycleStage != models.MQL {
		t.Errorf("Dana was updated to %+v", updated)
	}

	members, err := db.Table("list_members").
		Join("lists", "lists.id", "=", "list_members.list_id").
		WhereEq("lists.name", "Trade show").
		Count(client.Context())
	if err != nil || members != 2 {
		t.Errorf("the list has %d members: %v", members, err)
	}

	path := "/settings/imports/" + itoa(imp.ID)
	as.Get("/settings/imports").
		AssertProp("imports.0.status", "completed_with_skips").
		AssertProp("imports.0.counts.created", 2).
		AssertProp("lists.0.name", "Trade show")
	as.Get(path).
		AssertProp("breakdown.0.type", actions.ContactsType).
		AssertProp("breakdown.0.created", 1).
		AssertProp("breakdown.1.type", "Companies").
		AssertProp("breakdown.1.created", 1).
		AssertProp("reasons.0.count", 1).
		AssertProp("skipped.total", 3)
	as.Get(path+"?reason=invalid_value").
		AssertProp("skipped.total", 1).
		AssertProp("skipped.data.0.record", "Leo").
		AssertProp("skipped.data.0.detail", `Employees must be a number, got "lots".`)

	body := as.Get(path + "/skipped.csv").AssertOK().Body
	if !strings.Contains(body, "Reason,Detail,Record,Type,Email,First Name") ||
		!strings.Contains(body, "Email isn't valid,not-an-email,Bad Address,Contact,not-an-email") {
		t.Errorf("the skipped records CSV is:\n%s", body)
	}

	emails.AssertQueued(func(message mail.Message, email mail.QueuedEmail) bool {
		return message.Subject == "Your CSV file import finished" && message.Data.(map[string]any)["skipped"] == "3"
	})
	client.AssertDatabaseHas("user_notifications", db.Values{"kind": "import", "title": "Your CSV file import finished", "path": path})
}

func TestCSVImportsCheckTheMappingAndCanSkipExistingContacts(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User)
	client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail = "dana@contoso.com", "dana@contoso.com"
	})
	as := client.ActingAs(&admin)

	content := "Email,Name\ndana@contoso.com,Dana\n"
	as.Upload("/settings/imports/csv", url.Values{"mapping": {`["skip","name"]`}}, csvFile(content)).
		AssertInvalidMessage("mapping", "Map one column to Email.")
	as.Upload("/settings/imports/csv", url.Values{"mapping": {`["email"]`}}, csvFile(content)).
		AssertInvalidMessage("mapping", "Map every column, or set it to Do not import.")
	as.Upload("/settings/imports/csv", url.Values{"mapping": {`["email","shoe_size"]`}}, csvFile(content)).
		AssertInvalidMessage("mapping", "Pick a field for the Name column.")
	as.Upload("/settings/imports/csv", url.Values{"mapping": {`["email","name"]`}}, csvFile("")).
		AssertInvalid("file")
	client.ActingAs(&member).Upload("/settings/imports/csv", url.Values{"mapping": {`["email","name"]`}}, csvFile(content)).
		AssertForbidden()

	as.Upload("/settings/imports/csv", url.Values{"mapping": {`["email","name"]`}, "update_existing": {"0"}}, csvFile(content))

	imp, err := model.Query[models.Import]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if imp.Skipped != 1 || imp.Updated != 0 {
		t.Errorf("the import is %+v", imp)
	}
	as.Get("/settings/imports/"+itoa(imp.ID)).AssertProp("skipped.data.0.reason", "Contact already exists")
}

func TestCancelingAnImportStopsLaterSteps(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	imp := models.Import{Source: models.CSVImport, Name: "big.csv", UserID: &admin.ID, Status: models.ImportRunning, StartedAt: time.Now()}
	imp.Breakdown = db.NewJSON([]models.ImportTally{})
	if err := model.Create(client.Context(), &imp); err != nil {
		t.Fatal(err)
	}
	as := client.ActingAs(&admin)

	as.From("/settings/imports").Post("/settings/imports/"+itoa(imp.ID)+"/cancellation", nil).
		AssertFlash("toast.title", "Import canceled")
	as.Post("/settings/imports/"+itoa(imp.ID)+"/cancellation", nil).
		AssertFlash("toast.title", "This import already finished.")

	if err := (actions.ImportStep{ImportID: imp.ID}).Handle(client.Context()); err != nil {
		t.Fatal(err)
	}
	as.Get("/settings/imports").AssertProp("imports.0.status", "canceled")
}

func TestCSVImportsReadWindowsTextAndSkipValuesThatDoNotFit(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	setUp(client)
	mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.CustomField, func(field *models.CustomField) {
		field.Key, field.Label, field.Type = "seats", "Seats", models.NumberField
	})

	content := "Email,Name,Company,Seats\n" +
		"jose@example.com,Jos\xe9 Nu\xf1ez,Caf\xe9 Luz,5\n" +
		"long@example.com," + strings.Repeat("a", 256) + ",Never Made,5\n" +
		"nan@example.com,Nan,,NaN\n"
	client.ActingAs(&admin).From("/settings/imports").Upload("/settings/imports/csv", url.Values{
		"mapping": {`["email","name","company","custom.seats"]`},
	}, csvFile(content)).AssertFlash("toast.title", "CSV file import started")

	client.AssertDatabaseHas("imports", db.Values{"status": string(models.ImportCompletedSkipping), "created": 2, "skipped": 2})
	client.AssertDatabaseHas("contacts", db.Values{"email": "jose@example.com", "name": "José Nuñez"})
	client.AssertDatabaseHas("companies", db.Values{"name": "Café Luz"})
	client.AssertDatabaseCount("companies", 1)
	client.AssertDatabaseHas("import_skips", db.Values{"detail": "The name is longer than 255 characters."})
	client.AssertDatabaseHas("import_skips", db.Values{"detail": `Seats must be a number, got "NaN".`})
}
