// Package invites lets admins invite people, resend an invite, and cancel one.
package invites

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/mails"
	"app/models"
)

type NewInvite struct {
	Name      string      `json:"name"`
	Email     string      `json:"email" transform:"lowercase"`
	Role      models.Role `json:"role"`
	ManagerID *int64      `json:"manager_id"`
}

func (f *NewInvite) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255),
			rule.Message(rule.Unique("users", "email"), "Someone with this email already has an account.")),
		rule.Field(&f.Role, rule.Required, rule.In(models.Admin, models.Manager, models.Marketing, models.Member)),
		rule.Field(&f.ManagerID, rule.Exists("users", "id")),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewInvite]()
	if err != nil {
		return web.Fail(err)
	}
	if form.ManagerID != nil {
		if err := actions.CheckManager(r, *form.ManagerID, 0); err != nil {
			return web.Fail(err)
		}
	}

	user := models.User{Name: form.Name, Email: form.Email, Role: form.Role, Status: models.Invited, ManagerID: form.ManagerID}
	token := models.NewInviteToken()
	err = db.Transaction(r, func(tx context.Context) error {
		if err := model.Create(tx, &user); err != nil {
			return err
		}

		return model.Create(tx, &models.Invite{
			UserID:      user.ID,
			InvitedByID: models.CurrentUser(r).ID,
			TokenHash:   models.HashToken(token),
			ExpiresAt:   date.Now(tx).Add(models.InviteLifetime),
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := send(r, user, token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Invite sent to " + user.Email, "color": "success"})

	return web.Back()
}

// Update sends the invite again with a fresh link, so the old one stops working.
func Update(r *web.Request) *web.Response {
	invite, err := model.Query[models.Invite]().With("user").FromRoute(r, "invite")
	if err != nil {
		return web.Fail(err)
	}

	token := models.NewInviteToken()
	err = model.Update(r, &invite, db.Values{
		"invited_by_id": models.CurrentUser(r).ID,
		"token_hash":    models.HashToken(token),
		"expires_at":    date.Now(r).Add(models.InviteLifetime),
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := send(r, *invite.User, token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Invite sent again", "color": "success"})

	return web.Back()
}

// Destroy cancels the invite and removes the user it was for.
func Destroy(r *web.Request) *web.Response {
	invite, err := model.Query[models.Invite]().With("user").FromRoute(r, "invite")
	if err != nil {
		return web.Fail(err)
	}
	if invite.User.Status != models.Invited {
		return web.Abortf(http.StatusConflict, "%s already accepted the invite.", invite.User.Name)
	}

	if err := model.Delete(r, invite.User); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Invite canceled", "color": "success"})

	return web.Back()
}

func send(r *web.Request, user models.User, token string) error {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return err
	}

	return mail.To(user.MailAddress()).Queue(r, mails.Invite{
		Organization: settings.OrganizationName,
		InvitedBy:    models.CurrentUser(r).Name,
		Role:         user.Role,
		URL:          urls.To(r, "/invites/"+token),
	})
}
