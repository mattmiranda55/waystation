package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func setUp(client *laraveltest.Client) models.Settings {
	return client.Create(factories.Settings)
}

func TestGuestsAreSentToSignIn(t *testing.T) {
	client := tests.New(t)
	setUp(client)

	client.Get("/").AssertRedirect("/login")
}

func TestTheSignInPageNeedsSetupFirst(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertRedirect("/setup")
}

func TestTheSignInPageShowsTheOrganization(t *testing.T) {
	client := tests.New(t)
	settings := setUp(client)

	client.Get("/login").
		AssertOK().
		AssertInertia("Auth/Login").
		AssertProp("organization", settings.OrganizationName).
		AssertProp("passwordEnabled", true)
}

func TestUsersSignInWithTheirPassword(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {strings.ToUpper(user.Email)}, "password": {"password"}}).
		AssertRedirect("/contacts").
		AssertAuthenticatedAs(&user)
}

func TestAWrongPasswordDoesNotSignIn(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestSignInIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many sign-in attempts. Wait a minute and try again.").
		AssertGuest()
}

func TestDeactivatedUsersCannotSignIn(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User.State(factories.Deactivated))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestPasswordSignInCanBeTurnedOff(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PASSWORD_SIGN_IN": "false"}))
	setUp(client)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestUsersCanSignOut(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).
		AssertRedirect("/login").
		AssertGuest()
}

func TestTheFirstAdminIsCreatedWithTheSetupCode(t *testing.T) {
	client := tests.New(t)

	client.Get("/setup").AssertOK().AssertInertia("Auth/Setup")

	code, ok, err := cache.Get[string](client.Context(), "setup:code")
	if err != nil || !ok {
		t.Fatalf("no setup code was stored: %v", err)
	}

	form := url.Values{
		"code":                  {"AAAA-BBBB-CCCC"},
		"organization":          {"Northwind Traders"},
		"timezone":              {"Europe/Lisbon"},
		"name":                  {"Ana Costa"},
		"email":                 {"ana@northwind.io"},
		"password":              {"correct horse battery"},
		"password_confirmation": {"correct horse battery"},
	}
	client.Post("/setup", form).AssertInvalid("code").AssertGuest()

	form.Set("code", strings.ToLower(code))
	client.Post("/setup", form).
		AssertRedirect("/settings/email-sending").
		AssertAuthenticated()

	settings, err := models.CurrentSettings(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if settings.OrganizationName != "Northwind Traders" || settings.Timezone != "Europe/Lisbon" {
		t.Errorf("the settings are %+v", settings)
	}

	admin, err := model.Query[models.User]().WhereEq("email", "ana@northwind.io").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !admin.IsAdmin() {
		t.Errorf("the first user's role is %s, want admin", admin.Role)
	}

	client.NewBrowser().Get("/setup").AssertRedirect("/login")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	setUp(client)
	user := client.Create(factories.User)

	client.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("%d reset emails were queued, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertOK().AssertProp("expired", false)
	client.Get("/reset-password/not-a-token?email="+url.QueryEscape(user.Email)).AssertProp("expired", true)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"a new password here"},
		"password_confirmation": {"a new password here"},
	}).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"a new password here"}}).
		AssertAuthenticatedAs(&user)
}
