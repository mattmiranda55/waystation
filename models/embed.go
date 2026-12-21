package models

import (
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
)

type EmbedAccess string

const (
	EmbedUserTokens     EmbedAccess = "user"
	EmbedReadOnlyTokens EmbedAccess = "read_only"
)

var EmbedAccesses = []EmbedAccess{EmbedUserTokens, EmbedReadOnlyTokens}

// EmbedApp is another app that shows Waystation views in iframes. Its server signs embed tokens with the secret.
type EmbedApp struct {
	ID              int64                   `json:"id"`
	Name            string                  `json:"name"`
	AppID           string                  `json:"app_id"`
	Secret          crypt.Encrypted[string] `json:"-"`
	SecretHint      string                  `json:"secret_hint"`
	Origins         db.JSON[[]string]       `json:"origins"`
	Access          EmbedAccess             `json:"access"`
	CreatedByID     *int64                  `json:"-"`
	SecretRotatedAt *time.Time              `json:"secret_rotated_at"`
	LastUsedAt      *time.Time              `json:"last_used_at"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
	CreatedBy       *User                   `json:"-" model:"belongs_to,foreign_key=created_by_id"`
}

// EmbedSession keeps an embedded view signed in after its token is used. The page sends the session ID in a header
// because browsers block cookies in iframes from other sites.
type EmbedSession struct {
	ID          int64     `json:"id"`
	EmbedAppID  int64     `json:"embed_app_id"`
	UserID      *int64    `json:"user_id"`
	TokenHash   string    `json:"-"`
	SessionHash string    `json:"-"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
	App         *EmbedApp `json:"-" model:"belongs_to,foreign_key=embed_app_id"`
	User        *User     `json:"-" model:"belongs_to"`
}
