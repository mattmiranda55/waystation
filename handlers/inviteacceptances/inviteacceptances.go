// Package inviteacceptances shows an invite link and turns it into an account.
package inviteacceptances

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/microsoft"
)

type Acceptance struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *Acceptance) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(12), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	invite, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Auth/AcceptInvite", inertia.Props{
		"organization":     settings.OrganizationName,
		"microsoftEnabled": microsoft.Enabled(r),
		"passwordEnabled":  services.From(r).PasswordSignIn,
		"expired":          invite.IsExpired(date.Now(r)),
		"invite": map[string]any{
			"email":      invite.User.Email,
			"name":       invite.User.Name,
			"role":       invite.User.Role,
			"invited_by": invite.InvitedBy.Name,
		},
	})
}

func Store(r *web.Request) *web.Response {
	invite, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if !services.From(r).PasswordSignIn {
		return web.Invalid("password", "Password sign-in is turned off. Continue with Microsoft.")
	}
	if invite.IsExpired(date.Now(r)) {
		return web.Invalid("password", "This invite has expired. Ask "+invite.InvitedBy.Name+" to send a new one.")
	}

	form, err := r.Validate[Acceptance]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := invite.User
	err = db.Transaction(r, func(tx context.Context) error {
		err := model.Update(tx, user, db.Values{
			"name":              form.Name,
			"password":          hashed,
			"status":            models.Active,
			"email_verified_at": date.Now(tx),
		})
		if err != nil {
			return err
		}

		return model.Delete(tx, &invite)
	})
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Welcome to " + settings.OrganizationName, "color": "success"})

	return web.Redirect("/contacts")
}

func find(r *web.Request) (models.Invite, error) {
	invite, err := model.Query[models.Invite]().
		With("user", "invited_by").
		WhereEq("token_hash", models.HashToken(r.PathValue("token"))).
		First(r)
	if db.IsNotFound(err) {
		return invite, web.Errorf(http.StatusNotFound, "This invite link isn't valid. It may have been canceled or already used.")
	}

	return invite, err
}
