// Package users lists the install's users and edits who manages whom.
package users

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.User]().
		With("invite").
		WithCount("owned_contacts").
		InOrderOf("status", models.Active, models.Invited).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	rows := make([]map[string]any, len(users))
	for i, user := range users {
		methods := []string{}
		if user.Password != "" {
			methods = append(methods, "password")
		}
		if user.MicrosoftID != nil {
			methods = append(methods, "microsoft")
		}

		var inviteID *int64
		if user.Invite != nil {
			inviteID = &user.Invite.ID
		}

		rows[i] = map[string]any{
			"id":              user.ID,
			"name":            user.Name,
			"email":           user.Email,
			"role":            user.Role,
			"sign_in_methods": methods,
			"status":          user.Status,
			"last_active_at":  user.LastActiveAt,
			"contacts_owned":  *user.OwnedContactsCount,
			"manager_id":      user.ManagerID,
			"team":            user.Team,
			"invite_id":       inviteID,
		}
	}

	return inertia.Render("Settings/Users", inertia.Props{
		"users": rows,
	})
}

type Changes struct {
	Name      string `json:"name"`
	ManagerID *int64 `json:"manager_id"`
	Team      string `json:"team"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Message(rule.Required, "Enter a name."), rule.Max(255)),
		rule.Field(&f.ManagerID, rule.Exists("users", "id")),
		rule.Field(&f.Team, rule.Max(100)),
	)
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}

	if form.ManagerID != nil {
		if err := actions.CheckManager(r, *form.ManagerID, user.ID); err != nil {
			return web.Fail(err)
		}
	}

	var team *string
	if trimmed := strings.TrimSpace(form.Team); trimmed != "" {
		team = &trimmed
	}

	if err := model.Update(r, &user, db.Values{"name": strings.TrimSpace(form.Name), "manager_id": form.ManagerID, "team": team}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": user.Name + " updated", "color": "success"})

	return web.Back()
}
