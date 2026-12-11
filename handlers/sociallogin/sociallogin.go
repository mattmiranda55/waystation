// Package sociallogin sends people to Microsoft and handles every return trip: sign-in, invites, mailboxes and admin consent.
package sociallogin

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/microsoft"
)

func Redirect(r *web.Request) *web.Response {
	microsoft.SetIntent(r, microsoft.SignIn)

	return social.Redirect(r, social.Microsoft)
}

func Callback(r *web.Request) *web.Response {
	intent := microsoft.PullIntent(r)
	profile, err := social.User(r, social.Microsoft)
	if errors.Is(err, social.ErrDenied) {
		return web.Redirect(returnPath(intent))
	}
	if err != nil {
		return web.Fail(err)
	}

	switch {
	case intent == microsoft.Mailbox:
		return connectMailbox(r, profile)
	case intent == microsoft.Consent:
		return recordConsent(r, profile)
	case strings.HasPrefix(intent, microsoft.Invite):
		return acceptInvite(r, strings.TrimPrefix(intent, microsoft.Invite), profile)
	default:
		return signIn(r, profile)
	}
}

func returnPath(intent string) string {
	switch {
	case intent == microsoft.Mailbox:
		return "/account"
	case intent == microsoft.Consent:
		return "/settings/email-sending"
	case strings.HasPrefix(intent, microsoft.Invite):
		return "/invites/" + strings.TrimPrefix(intent, microsoft.Invite)
	default:
		return "/login"
	}
}

func problem(r *web.Request, path, message string) *web.Response {
	inertia.Flash(r, "toast", map[string]string{"title": message, "color": "error"})

	return web.Redirect(path)
}

func signIn(r *web.Request, profile *social.Profile) *web.Response {
	if auth.Check(r) {
		return web.Redirect("/contacts")
	}

	user, err := model.Query[models.User]().WhereEq("status", models.Active).WhereEq("microsoft_id", profile.ID).First(r)
	if db.IsNotFound(err) {
		email := strings.ToLower(profile.VerifiedEmail())
		if email == "" {
			return problem(r, "/login", "Microsoft didn't confirm the email address on this account. Ask an admin to add the xms_edov claim to the Entra app.")
		}

		user, err = model.Query[models.User]().WhereEq("status", models.Active).WhereEq("email", email).First(r)
		if db.IsNotFound(err) {
			return problem(r, "/login", email+" doesn't have a Waystation account. Ask an admin to invite you.")
		}
		if err != nil {
			return web.Fail(err)
		}
		if user.MicrosoftID != nil {
			return problem(r, "/login", "This Waystation account is linked to a different Microsoft account.")
		}
		if err := model.Update(r, &user, db.Values{"microsoft_id": profile.ID}); err != nil {
			return web.Fail(err)
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntended("/contacts")
}

func acceptInvite(r *web.Request, token string, profile *social.Profile) *web.Response {
	invite, err := model.Query[models.Invite]().
		With("user", "invited_by").
		WhereEq("token_hash", models.HashToken(token)).
		First(r)
	if db.IsNotFound(err) {
		return web.Abortf(http.StatusNotFound, "This invite link isn't valid. It may have been canceled or already used.")
	}
	if err != nil {
		return web.Fail(err)
	}

	back := "/invites/" + token
	if invite.IsExpired(date.Now(r)) {
		return problem(r, back, "This invite has expired. Ask "+invite.InvitedBy.Name+" to send a new one.")
	}
	if !strings.EqualFold(profile.VerifiedEmail(), invite.User.Email) {
		return problem(r, back, "Continue with the Microsoft account for "+invite.User.Email+".")
	}
	linked, err := model.Query[models.User]().WhereEq("microsoft_id", profile.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if linked {
		return problem(r, back, "This Microsoft account is already linked to another Waystation account.")
	}

	user := invite.User
	err = db.Transaction(r, func(tx context.Context) error {
		err := model.Update(tx, user, db.Values{
			"status":            models.Active,
			"email_verified_at": date.Now(tx),
			"microsoft_id":      profile.ID,
		})
		if err != nil {
			return err
		}

		return model.Delete(tx, &invite)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", map[string]string{"title": "Welcome to " + settings.OrganizationName, "color": "success"})

	return web.Redirect("/contacts")
}

func connectMailbox(r *web.Request, profile *social.Profile) *web.Response {
	if !auth.Check(r) {
		return web.Redirect("/login")
	}
	user := models.CurrentUser(r)

	me, err := microsoft.GetMe(r, profile.Token)
	if err != nil {
		return web.Fail(err)
	}
	if me.Mail == "" {
		return problem(r, "/account", me.UserPrincipalName+" has no Exchange mailbox. Connect an account with a Microsoft 365 mailbox.")
	}
	address := strings.ToLower(me.Mail)

	taken, err := model.Query[models.Mailbox]().With("user").WhereEq("address", address).WhereNe("user_id", user.ID).First(r)
	if err == nil {
		return problem(r, "/account", address+" is already connected for "+taken.User.Name+".")
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	mailbox, err := model.Query[models.Mailbox]().WhereEq("user_id", user.ID).First(r)
	switch {
	case err == nil:
		err = model.Update(r, &mailbox, db.Values{
			"address":      address,
			"token":        profile.Token,
			"status":       models.MailboxConnected,
			"connected_at": date.Now(r),
		})
	case db.IsNotFound(err):
		err = model.Create(r, &models.Mailbox{
			UserID:      user.ID,
			Address:     address,
			Token:       crypt.Encrypted[social.Token]{Value: profile.Token},
			Status:      models.MailboxConnected,
			ConnectedAt: date.Now(r),
		})
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ResumeForMailbox(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Mailbox connected", "color": "success"})

	return web.Redirect("/account")
}

func recordConsent(r *web.Request, profile *social.Profile) *web.Response {
	if !auth.Check(r) {
		return web.Redirect("/login")
	}
	user := models.CurrentUser(r)
	if !user.IsAdmin() {
		return web.Abortf(http.StatusForbidden, "Only admins can grant consent.")
	}

	tenant, _ := profile.Raw["tid"].(string)
	org, err := microsoft.GetOrganization(r, profile.Token)
	if err != nil {
		return web.Fail(err)
	}
	domains := make([]models.MicrosoftDomain, len(org.VerifiedDomains))
	for i, domain := range org.VerifiedDomains {
		domains[i] = models.MicrosoftDomain{Domain: domain.Name, Default: domain.IsDefault}
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	err = model.Update(r, settings, db.Values{
		"microsoft_tenant_id":     tenant,
		"microsoft_tenant_name":   org.DisplayName,
		"microsoft_domains":       db.JSON[[]models.MicrosoftDomain]{V: domains},
		"microsoft_consent_at":    date.Now(r),
		"microsoft_consent_by_id": user.ID,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Admin consent granted", "color": "success"})

	return web.Redirect("/settings/email-sending")
}
