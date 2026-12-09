package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Settings is the install's single row of organization settings. It exists once setup has run.
type Settings struct {
	ID                     int64     `json:"-"`
	OrganizationName       string    `json:"organization_name"`
	Timezone               string    `json:"timezone"`
	PasswordSignIn         bool      `json:"password_sign_in"`
	AutoAssociateCompanies bool      `json:"auto_associate_companies"`
	TrackOpens             bool      `json:"track_opens"`
	TrackClicks            bool      `json:"track_clicks"`
	CreatedAt              time.Time `json:"-"`
	UpdatedAt              time.Time `json:"-"`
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
