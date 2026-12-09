// Package tokens creates and revokes the signed-in user's API tokens, including ones apps got through OAuth.
package tokens

import (
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewToken struct {
	Name    string   `json:"name"`
	Access  string   `json:"access"`
	Scopes  []string `json:"scopes"`
	Expires string   `json:"expires"`
}

func (f *NewToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Access, rule.Required, rule.In("full", "scoped")),
		rule.Field(&f.Scopes, rule.Each(rule.In(models.Scopes...), rule.Distinct)),
		rule.Field(&f.Expires, rule.Required, rule.In("30", "90", "365", "never")),
	)
}

// Store creates a token and flashes its secret once. Only its hash is kept.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewToken]()
	if err != nil {
		return web.Fail(err)
	}

	token := models.APIToken{UserID: models.CurrentUser(r).ID, Kind: models.PersonalToken, Name: strings.TrimSpace(form.Name)}
	if form.Access == "scoped" {
		if len(form.Scopes) == 0 {
			return web.Invalid("scopes", "Pick at least one scope.")
		}
		token.Scopes = new(db.NewJSON(form.Scopes))
	}
	if form.Expires != "never" {
		days, _ := strconv.Atoi(form.Expires)
		token.ExpiresAt = new(date.Now(r).AddDate(0, 0, days))
	}

	secret := models.NewTokenSecret()
	token.TokenHash = models.HashToken(secret)
	if err := model.Create(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", secret)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.Query[models.APIToken]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereNull("revoked_at").
		FromRoute(r, "token")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &token, db.Values{"revoked_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	title := "Token revoked"
	if token.Kind == models.OAuthToken {
		title = token.Name + " disconnected"
	}
	inertia.Flash(r, "toast", map[string]string{"title": title, "color": "success"})

	return web.Back()
}
