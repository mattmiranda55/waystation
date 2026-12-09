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

func TestUsersCanEditTheirProfile(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	as := client.ActingAs(&user).From("/account")

	as.Get("/account").
		AssertOK().
		AssertInertia("Account/Show").
		AssertProp("account.sign_in_method", "password").
		AssertProp("sending.business_start", "09:00")

	as.Patch("/account", url.Values{"name": {"Ana Costa"}, "email": {other.Email}, "timezone": {"UTC"}}).
		AssertInvalidMessage("email", "Someone else already uses this email.")
	as.Patch("/account", url.Values{"name": {"Ana Costa"}, "email": {"Ana@Example.com"}, "timezone": {"Europe/Lisbon"}}).
		AssertFlash("toast.title", "Profile saved")

	as.Patch("/account/signature", url.Values{"text": {"Ana Costa\nNorthwind"}}).AssertFlash("toast.title", "Signature saved")
	as.Patch("/account/business-hours", url.Values{"days[]": {"Fri", "Mon"}, "start": {"17:00"}, "end": {"08:00"}}).
		AssertInvalidMessage("end", "End time must be after the start time.")
	as.Patch("/account/business-hours", url.Values{"days[]": {"Fri", "Mon"}, "start": {"08:30"}, "end": {"17:30"}}).
		AssertFlash("toast.title", "Business hours saved")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Email != "ana@example.com" || updated.Timezone != "Europe/Lisbon" || updated.Signature != "Ana Costa\nNorthwind" {
		t.Errorf("the user is %+v", updated)
	}
	if days := updated.BusinessDays.V; len(days) != 2 || days[0] != "Mon" || updated.BusinessStart != "08:30" {
		t.Errorf("the business hours are %v from %s", days, updated.BusinessStart)
	}
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	as := client.ActingAs(&user).From("/account")

	as.Patch("/account/password", url.Values{
		"current_password":      {"wrong password"},
		"password":              {"a brand new password"},
		"password_confirmation": {"a brand new password"},
	}).AssertInvalid("current_password")

	as.Patch("/account/password", url.Values{
		"current_password":      {"password"},
		"password":              {"a brand new password"},
		"password_confirmation": {"a brand new password"},
	}).AssertFlash("toast.title", "Password changed")

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"a brand new password"}}).
		AssertAuthenticatedAs(&user)
}

func TestUsersCanCreateAndRevokeAPITokens(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	someoneElses := client.Create(factories.APIToken)
	as := client.ActingAs(&user).From("/account")

	as.Post("/account/tokens", url.Values{"name": {"Sync"}, "access": {"scoped"}, "expires": {"30"}}).
		AssertInvalidMessage("scopes", "Pick at least one scope.")

	created := as.Post("/account/tokens", url.Values{
		"name":     {"Sync"},
		"access":   {"scoped"},
		"scopes[]": {"contacts:read"},
		"expires":  {"30"},
	})
	secret := created.Flash[string]("token")
	if secret == "" {
		t.Fatalf("the token secret wasn't flashed")
	}

	client.WithToken(secret).GetJSON("/api/v1/contacts").AssertOK()
	client.WithToken(secret).GetJSON("/api/v1/companies").AssertForbidden()

	token, err := model.Query[models.APIToken]().WhereEq("token_hash", models.HashToken(secret)).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token.ExpiresAt == nil {
		t.Error("the token never expires, want 30 days")
	}

	as.Delete("/account/tokens/" + itoa(someoneElses.ID)).AssertNotFound()
	as.Delete("/account/tokens/"+itoa(token.ID)).AssertFlash("toast.title", "Token revoked")
	client.WithToken(secret).GetJSON("/api/v1/contacts").AssertUnauthorized()
}

func TestSigningOutEverywhereEndsOtherSessions(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"}))
	setUp(client)
	user := client.Create(factories.User)
	login := url.Values{"email": {user.Email}, "password": {"password"}}

	laptop := client.NewBrowser()
	laptop.Post("/login", login).AssertAuthenticatedAs(&user)
	phone := client.NewBrowser()
	phone.Post("/login", login).AssertAuthenticatedAs(&user)

	laptop.Post("/logout", url.Values{"all_devices": {"true"}}).AssertRedirect("/login")

	phone.Get("/contacts").AssertRedirect("/login")
}
