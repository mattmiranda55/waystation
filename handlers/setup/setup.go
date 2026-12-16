// Package setup creates the organization and its first admin on a new install.
package setup

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const codeKey = "setup:code"

type Setup struct {
	Code         string `json:"code"`
	Organization string `json:"organization"`
	Timezone     string `json:"timezone"`
	Name         string `json:"name"`
	Email        string `json:"email" transform:"lowercase"`
	Password     string `json:"password"`
}

func (f *Setup) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
		rule.Field(&f.Organization, rule.Required, rule.Max(255)),
		rule.Field(&f.Timezone, rule.Required),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(12), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	if settings != nil {
		return web.RedirectRoute("login")
	}

	code, err := setupCode(r)
	if err != nil {
		return web.Fail(err)
	}
	slog.WarnContext(r, "Enter this code on the setup page to create the first admin.", "setup_code", code)

	return inertia.Render("Auth/Setup")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Setup]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "setup:" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("code", "Too many attempts. Wait a minute and try again."))
		}

		return web.Fail(err)
	}

	code, ok, err := cache.Get[string](r, codeKey)
	if err != nil {
		return web.Fail(err)
	}
	if !ok || subtle.ConstantTimeCompare([]byte(normalize(form.Code)), []byte(normalize(code))) != 1 {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("code", "That setup code doesn't match. Copy it again from the server log.")
	}

	if _, err := time.LoadLocation(form.Timezone); err != nil {
		return web.Invalid("timezone", "Pick a timezone from the list.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	admin := models.User{Name: form.Name, Email: form.Email, Password: hashed, Role: models.Admin, Timezone: form.Timezone}
	err = db.Transaction(r, func(tx context.Context) error {
		existing, err := model.Query[models.Settings]().Exists(tx)
		if err != nil {
			return err
		}
		if existing {
			return web.Errorf(http.StatusNotFound, "Waystation is already set up.")
		}

		if err := model.Create(tx, &models.Settings{
			OrganizationName:       form.Organization,
			Timezone:               form.Timezone,
			AutoAssociateCompanies: true,
			RequireOptIn:           true,
			TrackOpens:             true,
			TrackClicks:            true,
		}); err != nil {
			return err
		}

		return model.Create(tx, &admin)
	})
	if err != nil {
		return web.Fail(err)
	}

	_ = cache.Forget(r, codeKey)

	if err := auth.Login(r, &admin, true); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", inertia.Props{
		"title":       "Admin account created",
		"description": "Next, set up a sending domain so broadcasts can go out.",
		"color":       "success",
	})

	return web.Redirect("/settings/email-sending")
}

// setupCode returns the code that proves the person setting up can read the server log, making one on first use.
func setupCode(r *web.Request) (string, error) {
	code, ok, err := cache.Get[string](r, codeKey)
	if err != nil || ok {
		return code, err
	}

	raw := rand.Text()[:12]
	code = raw[:4] + "-" + raw[4:8] + "-" + raw[8:]

	return code, cache.Put(r, codeKey, code, 7*24*time.Hour)
}

func normalize(code string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
}
