package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTheUsersPageListsEveryone(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin), func(user *models.User) { user.Name = "Ana Admin" })
	member := client.Create(factories.User, func(user *models.User) {
		user.Name = "Ben Member"
		user.ManagerID = &admin.ID
		user.MicrosoftID = new("ms-ben")
	})
	client.Create(factories.Contact, func(contact *models.Contact) { contact.OwnerID = &member.ID })

	client.ActingAs(&admin).Get("/settings/users").
		AssertOK().
		AssertInertia("Settings/Users").
		AssertProp("users.1.name", "Ben Member").
		AssertProp("users.1.contacts_owned", 1).
		AssertProp("users.1.manager_id", admin.ID).
		AssertProp("users.1.sign_in_methods", []any{"password", "microsoft"})
}

func TestAdminsCanInviteSomeoneWhoThenSetsAPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).From("/settings/users").Post("/settings/invites", url.Values{
		"name":       {"Sam Okafor"},
		"email":      {"Sam@Northwind.io"},
		"role":       {"manager"},
		"manager_id": {itoa(admin.ID)},
	}).AssertRedirect("/settings/users").AssertFlash("toast.title", "Invite sent to sam@northwind.io")

	sent := emails.Queued[mails.Invite]()
	if len(sent) != 1 {
		t.Fatalf("%d invites were queued, want 1", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}

	client.Get(link.Path).
		AssertOK().
		AssertInertia("Auth/AcceptInvite").
		AssertProp("expired", false).
		AssertProp("invite.email", "sam@northwind.io").
		AssertProp("invite.invited_by", admin.Name)

	client.Post(link.Path, url.Values{
		"name":                  {"Samuel Okafor"},
		"password":              {"a long enough password"},
		"password_confirmation": {"a long enough password"},
	}).AssertRedirect("/contacts").AssertAuthenticated()

	sam, err := model.Query[models.User]().WhereEq("email", "sam@northwind.io").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sam.Status != models.Active || sam.Name != "Samuel Okafor" || sam.Role != models.Manager {
		t.Errorf("the new user is %+v", sam)
	}

	client.NewBrowser().Get(link.Path).AssertNotFound()
}

func TestInvitesExpireAndCanBeResentOrCanceled(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	as := client.ActingAs(&admin)

	as.Post("/settings/invites", url.Values{"name": {"Sam"}, "email": {"sam@northwind.io"}, "role": {"member"}})
	as.Post("/settings/invites", url.Values{"name": {"Sam"}, "email": {"sam@northwind.io"}, "role": {"member"}}).
		AssertInvalidMessage("email", "Someone with this email already has an account.")

	first := emails.Queued[mails.Invite]()[0].Mailable.URL
	path := strings.TrimPrefix(first, "http://localhost")

	client.Travel(8 * 24 * time.Hour)
	client.NewBrowser().Get(path).AssertProp("expired", true)
	client.NewBrowser().Post(path, url.Values{
		"name":                  {"Sam"},
		"password":              {"a long enough password"},
		"password_confirmation": {"a long enough password"},
	}).AssertInvalid("password")

	invite, err := model.Query[models.Invite]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	as.Patch("/settings/invites/"+itoa(invite.ID), nil).AssertFlash("toast.title", "Invite sent again")
	client.NewBrowser().Get(path).AssertNotFound()
	resent := emails.Queued[mails.Invite]()[1].Mailable.URL
	client.NewBrowser().Get(strings.TrimPrefix(resent, "http://localhost")).AssertProp("expired", false)

	as.Delete("/settings/invites/"+itoa(invite.ID)).AssertFlash("toast.title", "Invite canceled")
	exists, err := model.Query[models.User]().WhereEq("email", "sam@northwind.io").Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Error("canceling the invite kept the user")
	}
}

func TestAdminsCanChangeRolesButNotTheirOwn(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User)
	as := client.ActingAs(&admin)

	as.Patch("/settings/users/"+itoa(member.ID)+"/role", url.Values{"role": {"manager"}}).
		AssertFlash("toast.title", member.Name+" is now manager")
	as.Patch("/settings/users/"+itoa(admin.ID)+"/role", url.Values{"role": {"member"}}).AssertForbidden()

	updated, err := model.Find[models.User](client.Context(), member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Role != models.Manager {
		t.Errorf("the role is %s, want manager", updated.Role)
	}
}

func TestDeactivatedUsersCantSignInUntilReactivated(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User)
	as := client.ActingAs(&admin)

	as.Post("/settings/users/"+itoa(member.ID)+"/deactivation", nil).AssertFlash("toast.title", member.Name+" deactivated")
	as.Post("/settings/users/"+itoa(admin.ID)+"/deactivation", nil).AssertForbidden()

	client.NewBrowser().Post("/login", url.Values{"email": {member.Email}, "password": {"password"}}).AssertGuest()

	as.Delete("/settings/users/"+itoa(member.ID)+"/deactivation").AssertFlash("toast.title", member.Name+" reactivated")
	client.NewBrowser().Post("/login", url.Values{"email": {member.Email}, "password": {"password"}}).
		AssertAuthenticatedAs(&member)
}

func TestManagersCantReportToTheirOwnReports(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	manager := client.Create(factories.User.State(factories.Manager))
	member := client.Create(factories.User, func(user *models.User) { user.ManagerID = &manager.ID })
	as := client.ActingAs(&admin)

	as.Patch("/settings/users/"+itoa(manager.ID), url.Values{"name": {manager.Name}, "manager_id": {itoa(member.ID)}}).
		AssertInvalidMessage("manager_id", "Pick a manager who doesn't report to them.")

	as.Patch("/settings/users/"+itoa(manager.ID), url.Values{"name": {" Mara Lind "}, "manager_id": {itoa(admin.ID)}, "team": {"  Sales EMEA "}}).
		AssertFlash("toast.title", "Mara Lind updated")

	updated, err := model.Find[models.User](client.Context(), manager.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ManagerID == nil || *updated.ManagerID != admin.ID || updated.Team == nil || *updated.Team != "Sales EMEA" {
		t.Errorf("the manager is %v and the team is %v", updated.ManagerID, updated.Team)
	}
}

func TestAdminsCanSendAPasswordReset(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	setUp(client)
	admin := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User)

	client.ActingAs(&admin).Post("/settings/users/"+itoa(member.ID)+"/password-reset", nil).
		AssertFlash("toast.title", "Password reset email sent")

	if sent := emails.Queued[auth.ResetPasswordEmail](); len(sent) != 1 {
		t.Errorf("%d reset emails were queued, want 1", len(sent))
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
