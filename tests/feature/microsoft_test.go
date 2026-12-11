package feature_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services"
	"app/tests"
)

func microsoftClient(t *testing.T) *laraveltest.Client {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"MICROSOFT_CLIENT_ID":     "client-id",
		"MICROSOFT_CLIENT_SECRET": "client-secret",
		"MICROSOFT_TENANT":        "contoso-tenant",
	}))
	setUp(client)

	graph := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer graph-access" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/me":
			_ = json.NewEncoder(w).Encode(map[string]any{"mail": "Dana@Contoso.com", "userPrincipalName": "dana@contoso.com"})
		case "/organization":
			_ = json.NewEncoder(w).Encode(map[string]any{"value": []any{map[string]any{
				"displayName": "Contoso",
				"verifiedDomains": []any{
					map[string]any{"name": "contoso.com", "isDefault": true},
					map[string]any{"name": "contoso.onmicrosoft.com", "isDefault": false},
				},
			}}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(graph.Close)
	svc := services.From(client.Context())
	svc.HTTP = graph.Client()
	svc.GraphURL = graph.URL

	return client
}

func microsoftProfile(email string) *social.Profile {
	return &social.Profile{
		Provider:      social.Microsoft,
		ID:            "oid-" + email,
		Name:          "Dana Kim",
		Email:         email,
		EmailVerified: true,
		Token:         social.Token{Access: "graph-access", Refresh: "graph-refresh"},
		Raw:           map[string]any{"tid": "contoso-tenant"},
	}
}

func TestPeopleSignInWithMicrosoft(t *testing.T) {
	client := microsoftClient(t)
	dana := client.Create(factories.User, func(user *models.User) { user.Email = "dana@contoso.com" })

	client.Get("/login").AssertProp("microsoftEnabled", true)

	ms := client.FakeSocial(social.Microsoft, microsoftProfile("Dana@contoso.com"))
	ms.Get("/auth/microsoft/redirect").AssertRedirect("https://social.fake/microsoft/authorize")
	ms.Get("/auth/microsoft/callback").AssertRedirect("/contacts").AssertAuthenticated()
	client.AssertDatabaseHas("users", db.Values{"id": dana.ID, "microsoft_id": "oid-Dana@contoso.com"})
}

func TestMicrosoftSignInNeedsAnActiveAccount(t *testing.T) {
	client := microsoftClient(t)
	client.Create(factories.User.State(factories.Deactivated), func(user *models.User) { user.Email = "sam@contoso.com" })

	ms := client.FakeSocial(social.Microsoft, microsoftProfile("sam@contoso.com"))
	ms.Get("/auth/microsoft/redirect")
	ms.Get("/auth/microsoft/callback").
		AssertRedirect("/login").
		AssertFlash("toast.title", "sam@contoso.com doesn't have a Waystation account. Ask an admin to invite you.").
		AssertGuest()

	unverified := microsoftProfile("sam@contoso.com")
	unverified.EmailVerified = false
	client.FakeSocial(social.Microsoft, unverified).Get("/auth/microsoft/callback").AssertRedirect("/login").AssertGuest()

	client.FakeSocialDenied(social.Microsoft).Get("/auth/microsoft/callback").AssertRedirect("/login")
}

func TestInvitedPeopleJoinWithMicrosoft(t *testing.T) {
	client := microsoftClient(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin))
	client.ActingAs(&admin).Post("/settings/invites", url.Values{
		"name": {"Sam Okafor"}, "email": {"sam@contoso.com"}, "role": {"member"},
	})
	link, err := url.Parse(emails.Queued[mails.Invite]()[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Get(link.Path).AssertProp("microsoftEnabled", true)

	client.FakeSocial(social.Microsoft, microsoftProfile("someone@contoso.com")).Get(link.Path + "/microsoft")
	client.FakeSocial(social.Microsoft, microsoftProfile("someone@contoso.com")).Get("/auth/microsoft/callback").
		AssertRedirect(link.Path).
		AssertFlash("toast.title", "Continue with the Microsoft account for sam@contoso.com.")

	ms := client.FakeSocial(social.Microsoft, microsoftProfile("sam@contoso.com"))
	ms.Get(link.Path + "/microsoft").AssertRedirect("https://social.fake/microsoft/authorize")
	ms.Get("/auth/microsoft/callback").AssertRedirect("/contacts").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "sam@contoso.com", "status": "active", "microsoft_id": "oid-sam@contoso.com"})
	client.AssertDatabaseCount("invites", 0)
}

func TestRepsConnectTheirMailbox(t *testing.T) {
	client := microsoftClient(t)
	dana := client.Create(factories.User)
	as := client.ActingAs(&dana)

	as.Get("/account").AssertProp("mailbox", nil).AssertProp("microsoftEnabled", true)

	ms := as.FakeSocial(social.Microsoft, microsoftProfile("dana@contoso.com"))
	ms.Post("/account/mailbox", nil).AssertRedirect("https://social.fake/microsoft/authorize")
	ms.Get("/auth/microsoft/callback").AssertRedirect("/account").AssertFlash("toast.title", "Mailbox connected")

	mailbox, err := model.Query[models.Mailbox]().WhereEq("user_id", dana.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if mailbox.Address != "dana@contoso.com" || mailbox.Token.Value.Refresh != "graph-refresh" || mailbox.DailyLimit != 200 {
		t.Errorf("the mailbox is %+v", mailbox)
	}
	stored, err := db.Table("mailboxes").WhereEq("id", mailbox.ID).Value[string](client.Context(), "token")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(stored, "graph-refresh") {
		t.Error("the token is stored in plain text")
	}
	as.Get("/account").AssertProp("mailbox.address", "dana@contoso.com").AssertProp("mailbox.status", "connected")

	other := client.Create(factories.User)
	ms = client.ActingAs(&other).FakeSocial(social.Microsoft, microsoftProfile("dana@contoso.com"))
	ms.Post("/account/mailbox", nil)
	ms.Get("/auth/microsoft/callback").AssertFlash("toast.title", "dana@contoso.com is already connected for "+dana.Name+".")

	as.From("/account").Delete("/account/mailbox").AssertRedirect("/account").AssertFlash("toast.title", "Mailbox disconnected")
	client.AssertDatabaseCount("mailboxes", 0)
}

func TestAdminsGrantConsentAndRemindReps(t *testing.T) {
	client := microsoftClient(t)
	emails := mailtest.New(client)
	admin := client.Create(factories.User.State(factories.Admin), func(user *models.User) { user.Name = "Ada Admin" })
	rep := client.Create(factories.User, func(user *models.User) { user.Name = "Ben Rep" })
	as := client.ActingAs(&admin)

	as.Get("/settings/email-sending").
		AssertProp("microsoft.consent.granted", false).
		AssertProp("microsoft.tenant_id", "contoso-tenant").
		AssertProp("microsoft.mailboxes.1.status", "not_connected")

	ms := as.FakeSocial(social.Microsoft, microsoftProfile("it@contoso.com"))
	ms.Post("/settings/microsoft-consent", nil).AssertRedirect("https://social.fake/microsoft/authorize")
	ms.Get("/auth/microsoft/callback").AssertRedirect("/settings/email-sending").AssertFlash("toast.title", "Admin consent granted")

	as.Get("/settings/email-sending").
		AssertProp("microsoft.consent.granted", true).
		AssertProp("microsoft.consent.granted_by", "Ada Admin").
		AssertProp("microsoft.tenant_name", "Contoso").
		AssertProp("microsoft.domains.0.domain", "contoso.com").
		AssertProp("microsoft.domains.0.default", true)

	as.From("/settings/email-sending").Post("/settings/users/"+itoa(rep.ID)+"/mailbox-reminder", nil).
		AssertFlash("toast.title", "Reminder sent to Ben Rep")
	emails.AssertQueuedTimes[mails.MailboxReminder](1)

	client.ActingAs(&rep).Post("/settings/microsoft-consent", nil).AssertForbidden()
}
