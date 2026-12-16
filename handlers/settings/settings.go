// Package settings shows and saves the install's general settings.
package settings

import (
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Changes struct {
	OrganizationName       string                     `json:"organization_name"`
	Timezone               string                     `json:"timezone"`
	AutoAssociateCompanies bool                       `json:"auto_associate_companies"`
	FreeMailDomains        []string                   `json:"free_mail_domains"`
	TrackOpens             bool                       `json:"track_opens"`
	TrackClicks            bool                       `json:"track_clicks"`
	RequireOptIn           validation.Sometimes[bool] `json:"require_opt_in"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrganizationName, rule.Required, rule.Max(255)),
		rule.Field(&f.Timezone, rule.Required),
		rule.Field(&f.FreeMailDomains, rule.Max(500), rule.Each(rule.Max(255), rule.Regex(`(?i)^([a-z0-9-]+\.)+[a-z]{2,}$`).Message("Skipped domain #:position isn't a domain like example.com."))),
	)
}

func Show(r *web.Request) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/General", inertia.Props{
		"settings": settings,
		"signIn": map[string]any{
			"microsoft": map[string]any{"enabled": false, "tenant": nil},
			"password":  map[string]any{"enabled": services.From(r).PasswordSignIn},
		},
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := time.LoadLocation(form.Timezone); err != nil {
		return web.Invalid("timezone", "Pick a timezone from the list.")
	}

	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}

	domains := []string{}
	for _, domain := range form.FreeMailDomains {
		domain = strings.ToLower(strings.TrimSpace(domain))
		if !slices.Contains(domains, domain) {
			domains = append(domains, domain)
		}
	}
	slices.Sort(domains)

	err = model.Update(r, settings, db.Values{
		"organization_name":        form.OrganizationName,
		"timezone":                 form.Timezone,
		"auto_associate_companies": form.AutoAssociateCompanies,
		"free_mail_domains":        db.NewJSON(domains),
		"track_opens":              form.TrackOpens,
		"track_clicks":             form.TrackClicks,
		"require_opt_in":           form.RequireOptIn,
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Settings saved", "color": "success"})

	return web.Back()
}
