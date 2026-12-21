// Package account shows and saves the signed-in user's own account.
package account

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/microsoft"
)

var scopeLabels = map[string]string{
	"contacts:read":   "Read contacts",
	"contacts:write":  "Create and update contacts",
	"companies:read":  "Read companies",
	"companies:write": "Create and update companies",
	"lists:read":      "Read lists and segments",
	"broadcasts:read": "Read broadcasts",
	"sequences:read":  "Read sequences",
	"reports:read":    "Read reports",
	"notes:write":     "Add notes",
	"tasks:read":      "Read tasks",
	"tasks:write":     "Create and update tasks",
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	tokens, err := model.Query[models.APIToken]().
		WhereEq("user_id", user.ID).
		WhereNull("revoked_at").
		OrderByDesc("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	personal := []map[string]any{}
	apps := []map[string]any{}
	for _, token := range tokens {
		if token.Kind == models.OAuthToken {
			apps = append(apps, map[string]any{
				"id":           token.ID,
				"name":         token.Name,
				"connected_at": token.CreatedAt,
				"last_used_at": token.LastUsedAt,
			})
			continue
		}

		var scopes []string
		if token.Scopes != nil {
			scopes = token.Scopes.V
		}
		personal = append(personal, map[string]any{
			"id":           token.ID,
			"name":         token.Name,
			"scopes":       scopes,
			"created_at":   token.CreatedAt,
			"last_used_at": token.LastUsedAt,
			"expires_at":   token.ExpiresAt,
		})
	}

	scopes := make([]map[string]string, len(models.Scopes))
	for i, scope := range models.Scopes {
		scopes[i] = map[string]string{"value": scope, "label": scopeLabels[scope]}
	}

	mcpURL, err := urls.Route(r, "api.mcp")
	if err != nil {
		return web.Fail(err)
	}

	var mailbox any
	connected, err := model.Query[models.Mailbox]().WhereEq("user_id", user.ID).First(r)
	if err == nil {
		sent, err := actions.SentToday(r, user, &connected)
		if err != nil {
			return web.Fail(err)
		}
		mailbox = map[string]any{
			"address":      connected.Address,
			"status":       connected.Status,
			"connected_at": connected.ConnectedAt,
			"daily_limit":  connected.DailyLimit,
			"sent_today":   sent,
		}
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	signIn := "password"
	if user.Password == "" {
		signIn = "microsoft"
	}

	return inertia.Render("Account/Show", inertia.Props{
		"account": map[string]any{
			"name":           user.Name,
			"email":          user.Email,
			"timezone":       user.Timezone,
			"sign_in_method": signIn,
		},
		"mailbox":   mailbox,
		"signature": user.Signature,
		"sending": map[string]any{
			"business_days":  user.BusinessDays.V,
			"business_start": user.BusinessStart,
			"business_end":   user.BusinessEnd,
		},
		"mcpUrl":           mcpURL,
		"tokenScopes":      scopes,
		"tokens":           personal,
		"connectedApps":    apps,
		"microsoftEnabled": microsoft.Enabled(r),
	})
}

type Profile struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Timezone string `json:"timezone"`
}

func (f *Profile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Timezone, rule.Required),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Profile]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := time.LoadLocation(form.Timezone); err != nil {
		return web.Invalid("timezone", "Pick a timezone from the list.")
	}

	user := models.CurrentUser(r)
	taken, err := model.Query[models.User]().WhereEq("email", form.Email).WhereNe("id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("email", "Someone else already uses this email.")
	}

	err = model.Update(r, user, db.Values{
		"name":     strings.TrimSpace(form.Name),
		"email":    form.Email,
		"timezone": form.Timezone,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Profile saved", "color": "success"})

	return web.Back()
}
