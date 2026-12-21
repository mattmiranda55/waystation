package models

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"time"

	"go.laravel.com/db"
)

const TokenPrefix = "wst_"

type TokenKind string

const (
	PersonalToken TokenKind = "personal"
	OAuthToken    TokenKind = "oauth"
)

var Scopes = []string{
	"contacts:read",
	"contacts:write",
	"companies:read",
	"companies:write",
	"lists:read",
	"broadcasts:read",
	"sequences:read",
	"reports:read",
	"notes:write",
	"tasks:read",
	"tasks:write",
}

var ScopeLabels = map[string]string{
	"contacts:read":   "Read contacts",
	"contacts:write":  "Add, edit and delete contacts",
	"companies:read":  "Read companies",
	"companies:write": "Add, edit and delete companies",
	"lists:read":      "Read lists and segments",
	"broadcasts:read": "Read broadcasts",
	"sequences:read":  "Read sequences",
	"reports:read":    "Read reports",
	"notes:write":     "Add, edit and delete notes",
	"tasks:read":      "Read tasks",
	"tasks:write":     "Add, edit and delete tasks",
}

type APIToken struct {
	ID         int64              `json:"id"`
	UserID     int64              `json:"user_id"`
	Kind       TokenKind          `json:"kind" db:",default"`
	Name       string             `json:"name"`
	TokenHash  string             `json:"-"`
	Scopes     *db.JSON[[]string] `json:"scopes"`
	ExpiresAt  *time.Time         `json:"expires_at"`
	LastUsedAt *time.Time         `json:"last_used_at"`
	RevokedAt  *time.Time         `json:"revoked_at"`
	// OAuthGrantID is the connection an OAuth app's access token belongs to.
	OAuthGrantID *int64    `json:"-" db:"oauth_grant_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (APIToken) TableName() string {
	return "api_tokens"
}

func NewTokenSecret() string {
	return NewSecret(TokenPrefix)
}

// NewSecret returns prefix and 40 random base32 characters.
func NewSecret(prefix string) string {
	return prefix + rand.Text() + rand.Text()[:14]
}

func HashToken(secret string) string {
	sum := sha256.Sum256([]byte(secret))

	return hex.EncodeToString(sum[:])
}

func (t *APIToken) IsExpired(now time.Time) bool {
	return t.ExpiresAt != nil && !t.ExpiresAt.After(now)
}

// A token with no scopes stored has every scope...
func (t *APIToken) HasScope(scope string) bool {
	return t.Scopes == nil || slices.Contains(t.Scopes.V, scope)
}
