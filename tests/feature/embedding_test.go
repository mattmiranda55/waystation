package feature_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func embedApp(t *testing.T, client *laraveltest.Client, access models.EmbedAccess) (models.EmbedApp, string) {
	t.Helper()
	admin := client.Create(factories.User.State(factories.Admin))
	app, secret, err := actions.AddEmbedApp(client.Context(), actions.EmbedAppForm{
		Name: "Support desk", Origins: []string{"https://support.example.com"}, Access: access,
	}, &admin)
	if err != nil {
		t.Fatal(err)
	}

	return app, secret
}

func embedToken(t *testing.T, appID, secret string, claims map[string]any) string {
	t.Helper()
	encode := func(value any) string {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return base64.RawURLEncoding.EncodeToString(raw)
	}
	now := time.Now().Unix()
	payload := map[string]any{"iss": appID, "sub": nil, "iat": now, "exp": now + 300}
	for key, value := range claims {
		payload[key] = value
	}
	unsigned := encode(map[string]string{"alg": "HS256", "typ": "JWT"}) + "." + encode(payload)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(unsigned))

	return unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func TestAdminsManageHostApps(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	manager := client.Create(factories.User.State(factories.Manager))
	as := client.ActingAs(&admin).From("/settings/embedding")

	client.ActingAs(&manager).Get("/settings/embedding").AssertForbidden()
	as.PostJSON("/settings/embedding/apps", map[string]any{
		"name": "Portal", "origins": []string{"https://portal.example.com/app"}, "access": "user",
	}).AssertInvalidMessage("origins.0", "Use https:// origins with no path, such as https://app.example.com.")

	added := as.PostJSON("/settings/embedding/apps", map[string]any{
		"name": "Portal", "origins": []string{"https://Portal.example.com", "http://localhost:3000"}, "access": "user",
	})
	secret := added.Flash[map[string]string]("embedSecret")
	app, err := model.Query[models.EmbedApp]().WhereEq("name", "Portal").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if secret["app_id"] != app.AppID || app.Secret.Value != secret["secret"] || app.SecretHint != secret["secret"][len(secret["secret"])-4:] {
		t.Errorf("flashed %v for %s", secret, app.AppID)
	}
	as.Get("/settings/embedding").AssertOK().
		AssertProp("apps.0.origins.0", "https://portal.example.com").
		AssertProp("apps.0.created_by", admin.Name).
		AssertPropMissing("apps.0.secret")

	token := embedToken(t, app.AppID, secret["secret"], nil)
	client.Get("/embed/dashboards/1?token=" + token)
	rotated := as.Put("/settings/embedding/apps/"+itoa(app.ID)+"/secret", nil).Flash[map[string]string]("embedSecret")
	if rotated["secret"] == secret["secret"] {
		t.Error("the secret didn't change")
	}
	if count, err := db.Table("embed_sessions").WhereEq("embed_app_id", app.ID).Count(client.Context()); err != nil || count != 0 {
		t.Errorf("%d sessions left after rotating: %v", count, err)
	}

	as.Delete("/settings/embedding/apps/"+itoa(app.ID)).AssertFlash("toast.title", "Portal removed")
}

func TestReadOnlyTokensShowContactsAndEveryoneDashboards(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	app, secret := embedApp(t, client, models.EmbedReadOnlyTokens)
	company := client.Create(factories.Company, func(company *models.Company) { company.Domain = new("northwind.io") })
	contact := client.Create(factories.Contact, func(contact *models.Contact) {
		contact.Email, contact.NormalizedEmail, contact.CompanyID = "J.Alvarez@northwind.io", "j.alvarez@northwind.io", &company.ID
	})
	owner := client.Create(factories.User.State(factories.Admin))
	client.ActingAs(&owner).Post("/dashboards", url.Values{"name": {"Private"}})
	client.ActingAs(&owner).Post("/dashboards", url.Values{"name": {"Company"}})
	private := dashboardID(t, client, owner, "Private")
	public := dashboardID(t, client, owner, "Company")
	client.ActingAs(&owner).PutJSON("/dashboards/"+itoa(public)+"/sharing", map[string]any{"sharing": "everyone"})

	token := embedToken(t, app.AppID, secret, nil)
	page := client.Get("/embed/contacts?email="+url.QueryEscape("j.alvarez@northwind.io")+"&token="+token).AssertOK().
		AssertInertia("Embed/Contact").
		AssertHeader("Content-Security-Policy", "frame-ancestors https://support.example.com").
		AssertHeader("Referrer-Policy", "no-referrer").
		AssertProp("contact.id", contact.ID).
		AssertProp("embed.read_only", true).
		AssertProp("activity.0.type", "created")
	session := page.Prop[string]("embed.session")

	client.Get("/embed/contacts/"+itoa(contact.ID)+"?token="+token).AssertUnauthorized().
		AssertProp("message", "This embed token was already used. Sign a new token for each page load.")

	embedded := client.WithHeader("X-Embed-Session", session)
	embedded.Get("/embed/companies/"+itoa(company.ID)).AssertOK().AssertProp("contacts.0.id", contact.ID)
	embedded.Get("/embed/companies?domain=Northwind.io").AssertOK().AssertProp("company.id", company.ID)
	embedded.Post("/embed/contacts/"+itoa(contact.ID)+"/notes", url.Values{"body": {"Hi"}}).AssertForbidden().
		AssertProp("message", "Read-only views can't add notes.")
	embedded.Get("/embed/dashboards/"+itoa(private)).AssertForbidden().
		AssertProp("message", "Read-only views only show dashboards shared with everyone.")
	embedded.Get("/embed/dashboards/"+itoa(public)).AssertOK().AssertInertia("Embed/Dashboard").AssertProp("single", false)
	embedded.Get("/embed/contacts/999999").AssertNotFound().AssertInertia("Embed/Unavailable")

	client.WithHeader("X-Embed-Session", "nope").Get("/embed/contacts/"+itoa(contact.ID)).AssertUnauthorized().
		AssertProp("message", "This view timed out. Reload the page to load it again.")
	client.Get("/embed/contacts/"+itoa(contact.ID)).AssertUnauthorized().
		AssertProp("message", "This view needs an embed token. Reload the page to get a new one.")
}

func TestUserTokensActAsTheUser(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	app, secret := embedApp(t, client, models.EmbedUserTokens)
	manager := client.Create(factories.User.State(factories.Manager))
	rep := client.Create(factories.User, func(user *models.User) { user.ManagerID = &manager.ID })
	outsider := client.Create(factories.User)
	contact := client.Create(factories.Contact)

	client.ActingAs(&manager).Post("/dashboards", url.Values{"name": {"Team weekly"}})
	id := dashboardID(t, client, manager, "Team weekly")
	path := "/dashboards/" + itoa(id)
	client.ActingAs(&manager).Post(path+"/widgets", url.Values{"metric": {"tasks_completed"}, "visualization": {"stat"}})
	client.ActingAs(&manager).Post(path+"/widgets", url.Values{"metric": {"email_sent"}, "visualization": {"stat"}})
	client.ActingAs(&manager).PutJSON(path+"/sharing", map[string]any{"sharing": "team", "team_id": manager.ID})

	repSession := client.Get("/embed"+path+"?token="+embedToken(t, app.AppID, secret, map[string]any{"sub": rep.Email})).
		AssertOK().AssertProp("embed.read_only", false).Prop[string]("embed.session")
	widgets := client.ActingAs(&manager).Get(path).Prop[[]map[string]any]("widgets")
	widgetID := int64(widgets[1]["id"].(float64))
	embedded := client.WithHeader("X-Embed-Session", repSession)
	embedded.Get("/embed"+path+"/widgets/"+itoa(widgetID)).AssertOK().AssertProp("single", true).AssertProp("widgets.0.metric", "email_sent")

	client.ActingAs(&manager).PutJSON(path+"/layout", map[string]any{"widgets": []map[string]any{
		{"id": widgetID, "metric": "email_sent", "visualization": "stat", "size": "small"},
	}})
	embedded.Get("/embed"+path+"/widgets/"+itoa(widgetID)).AssertOK().AssertProp("widgets.0.id", widgetID)
	embedded.Get("/embed"+path+"/widgets/"+itoa(int64(widgets[0]["id"].(float64)))).AssertForbidden().
		AssertProp("message", "This widget is no longer on the dashboard. Ask the dashboard owner for a new embed code.")

	embedded.Post("/embed/contacts/"+itoa(contact.ID)+"/notes", url.Values{"body": {"Called about renewal"}}).
		AssertRedirect("/embed/contacts/" + itoa(contact.ID))
	note, err := model.Query[models.Note]().WhereEq("contact_id", contact.ID).First(client.Context())
	if err != nil || note.UserID == nil || *note.UserID != rep.ID {
		t.Errorf("note %+v: %v", note, err)
	}

	client.Get("/embed"+path+"?token="+embedToken(t, app.AppID, secret, map[string]any{"sub": outsider.Email})).AssertForbidden().
		AssertProp("message", "The user in the embed token can't see this.")

	if err := actions.UpdateEmbedApp(client.Context(), &app, actions.EmbedAppForm{
		Name: app.Name, Origins: app.Origins.V, Access: models.EmbedReadOnlyTokens,
	}); err != nil {
		t.Fatal(err)
	}
	embedded.Get("/embed/contacts/" + itoa(contact.ID)).AssertUnauthorized()
}

func TestBadEmbedTokensAreRefused(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	app, secret := embedApp(t, client, models.EmbedReadOnlyTokens)
	contact := client.Create(factories.Contact)
	now := time.Now().Unix()
	path := "/embed/contacts/" + itoa(contact.ID) + "?token="

	for token, message := range map[string]string{
		"not-a-token": "The embed token can't be read. Sign it as a JWT with HS256.",
		embedToken(t, "emb_unknown", secret, nil):                                            "No host app has the app ID in the token's iss. Copy it from Settings, Embedding.",
		embedToken(t, app.AppID, "wrong", nil):                                               "The token's signature doesn't match. Sign it with Support desk's current secret.",
		embedToken(t, app.AppID, secret, map[string]any{"iat": now - 900, "exp": now - 600}): "The embed token expired. Reload the page to get a new one.",
		embedToken(t, app.AppID, secret, map[string]any{"exp": now + 601}):                   "The token lives longer than 10 minutes. Set exp at most 10 minutes after iat.",
		embedToken(t, app.AppID, secret, map[string]any{"iat": now + 120, "exp": now + 300}): "The token's iat is in the future. Check the clock on the server that signs tokens.",
		embedToken(t, app.AppID, secret, map[string]any{"sub": "someone@example.com"}):       "Support desk only takes read-only tokens. Leave sub empty.",
	} {
		client.Get(path+token).AssertUnauthorized().AssertInertia("Embed/Unavailable").AssertProp("message", message).
			AssertHeader("Content-Security-Policy", "frame-ancestors *")
	}

	userApp, userSecret := embedApp(t, client, models.EmbedUserTokens)
	client.Get(path+embedToken(t, userApp.AppID, userSecret, map[string]any{"sub": "nobody@example.com"})).AssertUnauthorized().
		AssertProp("message", "No active Waystation user has the email in the token's sub.")

	if err := model.Update(client.Context(), &app, db.Values{"last_used_at": nil}); err != nil {
		t.Fatal(err)
	}
	client.Get(path + embedToken(t, app.AppID, secret, nil)).AssertOK()
	if err := model.Refresh(client.Context(), &app); err != nil {
		t.Fatal(err)
	}
	if app.LastUsedAt == nil || app.LastUsedAt.Before(date.Now(client.Context()).Add(-time.Minute)) {
		t.Errorf("last used %v", app.LastUsedAt)
	}
}

func TestPruningEndsTimedOutEmbedSessions(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	app, secret := embedApp(t, client, models.EmbedReadOnlyTokens)
	contact := client.Create(factories.Contact)
	session := client.Get("/embed/contacts/" + itoa(contact.ID) + "?token=" + embedToken(t, app.AppID, secret, nil)).Prop[string]("embed.session")

	if _, err := db.Table("embed_sessions").WhereEq("embed_app_id", app.ID).Update(client.Context(), db.Values{"expires_at": date.Now(client.Context()).Add(-time.Second)}); err != nil {
		t.Fatal(err)
	}
	client.WithHeader("X-Embed-Session", session).Get("/embed/contacts/" + itoa(contact.ID)).AssertUnauthorized()
	if err := actions.PruneEmbedSessions(client.Context()); err != nil {
		t.Fatal(err)
	}
	if exists, err := db.Table("embed_sessions").Exists(client.Context()); err != nil || exists {
		t.Errorf("sessions left: %v %v", exists, err)
	}
}
