package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Settings is the install's single row of organization settings. It exists once setup has run.
type Settings struct {
	ID                     int64                       `json:"-"`
	OrganizationName       string                      `json:"organization_name"`
	Timezone               string                      `json:"timezone"`
	AutoAssociateCompanies bool                        `json:"auto_associate_companies"`
	TrackOpens             bool                        `json:"track_opens"`
	RequireOptIn           bool                        `json:"require_opt_in"`
	FreeMailDomains        db.JSON[[]string]           `json:"free_mail_domains" db:",default"`
	TrackClicks            bool                        `json:"track_clicks"`
	MicrosoftTenantID      *string                     `json:"-"`
	MicrosoftTenantName    *string                     `json:"-"`
	MicrosoftDomains       *db.JSON[[]MicrosoftDomain] `json:"-"`
	MicrosoftConsentAt     *time.Time                  `json:"-"`
	MicrosoftConsentByID   *int64                      `json:"-"`
	MicrosoftConsentBy     *User                       `json:"-" model:"belongs_to,foreign_key=microsoft_consent_by_id"`
	LeadFallbackOwnerID    *int64                      `json:"-"`
	SlackActions           db.JSON[[]string]           `json:"-" db:",default"`
	BrandColor             *string                     `json:"-"`
	BrandLogo              *string                     `json:"-"`
	BrandLogoDark          *string                     `json:"-"`
	CreatedAt              time.Time                   `json:"-"`
	UpdatedAt              time.Time                   `json:"-"`
}

type MicrosoftDomain struct {
	Domain  string `json:"domain"`
	Default bool   `json:"default"`
}

func (Settings) TableName() string {
	return "settings"
}

// CurrentSettings returns the install's settings, or nil before setup has run.
func CurrentSettings(ctx context.Context) (*Settings, error) {
	settings, err := model.Query[Settings]().First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &settings, nil
}

// AllowsSlack reports whether admins left the Slack button for the action turned on.
func (s *Settings) AllowsSlack(action string) bool {
	return slices.Contains(s.SlackActions.V, action)
}
