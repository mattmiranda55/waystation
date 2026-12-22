package feature_test

import (
	"net/url"
	"path/filepath"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// fakeSendy stands in for a Sendy MySQL database. Only a database named sendy has Sendy's tables.
func fakeSendy(t *testing.T, client *laraveltest.Client) {
	dir := t.TempDir()
	seeded := filepath.Join(dir, "sendy.sqlite")
	conn, err := db.Open(db.Config{URL: "sqlite:" + seeded}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	ctx := client.Context()
	for _, statement := range []string{
		"create table lists (id integer primary key, name text)",
		"create table subscribers (id integer primary key, name text, email text, list integer, unsubscribed integer default 0, bounced integer default 0, complaint integer default 0)",
		"create table templates (id integer primary key, template_name text, html_text text)",
		"insert into lists values (1, 'Newsletter'), (2, 'Customers')",
		`insert into subscribers (id, name, email, list, unsubscribed, bounced, complaint) values
			(1, 'Ana Costa', 'ana@contoso.com', 1, 0, 0, 0),
			(2, 'Ana Costa', 'ana@contoso.com', 2, 0, 0, 0),
			(3, 'Bo Lind', 'bo@contoso.com', 1, 1, 0, 0),
			(4, '', 'not-an-email', 1, 0, 0, 0),
			(5, 'Cy Moss', 'cy@contoso.com', 2, 0, 1, 0),
			(6, 'Di Park', 'di@contoso.com', 2, 0, 0, 1)`,
		`insert into templates values
			(1, 'Welcome', '<p>Hello</p>'),
			(2, 'Monthly', '<p>Hi [Name,fallback=there]</p><unsubscribe>Leave</unsubscribe> [Email]')`,
	} {
		if _, err := conn.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	conn.Close()

	services.From(ctx).OpenSendy = func(raw string) (*db.DB, error) {
		parsed, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.Path != "/sendy" {
			return db.Open(db.Config{URL: "sqlite:" + filepath.Join(dir, "empty.sqlite")}, sqlite.Driver)
		}
		return db.Open(db.Config{URL: "sqlite:" + seeded}, sqlite.Driver)
	}
}

func TestAdminsImportFromSendy(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.Template, func(template *models.Template) { template.Name = "Welcome" })
	fakeSendy(t, client)
	as := client.ActingAs(&admin).From("/settings/imports")
	form := map[string]any{"host": "sendy-db.internal", "port": 3306, "database": "sendy", "username": "sendy", "password": "secret"}

	wrong := maps(form, "database", "wordpress")
	as.PostJSON("/settings/imports/sendy/connection", wrong).
		AssertInvalidMessage("host", "wordpress doesn't look like a Sendy database. It has no lists or subscribers table.")
	as.PostJSON("/settings/imports/sendy/connection", maps(form, "port", 0)).AssertInvalid("port")
	as.PostJSON("/settings/imports/sendy/connection", form).
		AssertFlash("toast.title", "Connected to sendy").
		AssertFlash("toast.description", "2 lists and 5 subscribers to import.")

	as.PostJSON("/settings/imports/sendy", form).AssertFlash("toast.title", "Sendy import started")

	imp, err := model.Query[models.Import]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if imp.Name != "Sendy database sendy on sendy-db.internal" || imp.Status != models.ImportCompletedSkipping ||
		imp.Credentials != nil || imp.Suppressed != 3 || imp.Created != 4 {
		t.Fatalf("the import is %+v", imp)
	}

	for list, want := range map[string][]string{
		"Newsletter": {"ana@contoso.com", "bo@contoso.com"},
		"Customers":  {"ana@contoso.com", "cy@contoso.com", "di@contoso.com"},
	} {
		emails, err := db.Table("list_members").
			Join("lists", "lists.id", "=", "list_members.list_id").
			Join("contacts", "contacts.id", "=", "list_members.contact_id").
			WhereEq("lists.name", list).
			OrderBy("contacts.normalized_email").
			Pluck[string](client.Context(), "contacts.normalized_email")
		if err != nil || !slices.Equal(emails, want) {
			t.Errorf("%s has members %v: %v", list, emails, err)
		}
	}

	type suppression struct {
		Email  string `db:"email"`
		Reason string `db:"reason"`
	}
	suppressed, err := db.Table("suppressions").Select("email", "reason").OrderBy("email").Get[suppression](client.Context())
	if err != nil || !slices.Equal(suppressed, []suppression{
		{"bo@contoso.com", "unsubscribe"}, {"cy@contoso.com", "hard_bounce"}, {"di@contoso.com", "complaint"},
	}) {
		t.Errorf("the suppressions are %v: %v", suppressed, err)
	}

	monthly, err := model.Query[models.Template]().WhereEq("name", "Monthly").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if monthly.HTML != `<p>Hi {{contact.first_name|there}}</p><a href="{{unsubscribe_url}}">Leave</a> {{contact.email}}` {
		t.Errorf("the template HTML is %s", monthly.HTML)
	}

	as.Get("/settings/imports/"+itoa(imp.ID)).
		AssertProp("skipped.data.0.record", "not-an-email").
		AssertProp("skipped.data.0.reason", "Email isn't valid").
		AssertProp("skipped.data.1.record", "Welcome").
		AssertProp("skipped.data.1.source_id", "1")
}

func maps(form map[string]any, key string, value any) map[string]any {
	copied := map[string]any{}
	for k, v := range form {
		copied[k] = v
	}
	copied[key] = value

	return copied
}

func TestASendyImportTriesAgainAfterADroppedConnection(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	fakeSendy(t, client)
	jobs := queuetest.New(client, queuetest.Only(actions.ImportStep{}))
	client.ActingAs(&admin).From("/settings/imports").PostJSON("/settings/imports/sendy", map[string]any{
		"host": "sendy-db.internal", "port": 3306, "database": "sendy", "username": "sendy", "password": "secret",
	}).AssertFlash("toast.title", "Sendy import started")
	step := jobs.Pushed[actions.ImportStep]()[0].Job

	services.From(client.Context()).OpenSendy = func(string) (*db.DB, error) {
		return db.Open(db.Config{URL: "mysql://sendy:secret@127.0.0.1:1/sendy"}, mysql.Driver)
	}
	err := step.Handle(client.Context())
	if err == nil {
		t.Fatal("the dropped connection wasn't reported")
	}
	client.AssertDatabaseHas("imports", db.Values{"status": string(models.ImportRunning)})

	if err := step.Failed(client.Context(), err); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("imports", db.Values{
		"status": string(models.ImportFailed),
		"error":  "Waystation lost its connection to the database it was importing from. Check that it's running, then start the import again.",
	})
}
