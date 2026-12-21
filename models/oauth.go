package models

import (
	"net/url"
	"time"

	"go.laravel.com/db"
)

// RefreshTokenPrefix marks OAuth refresh tokens so secret scanners can spot leaked ones.
const RefreshTokenPrefix = "wsr_"

// OAuthClient is an MCP client that signs users in through OAuth. A client registers itself, or its client ID is the
// URL of a metadata document Waystation fetches.
type OAuthClient struct {
	ID               int64             `json:"id"`
	ClientID         string            `json:"client_id"`
	Name             string            `json:"name"`
	RedirectURIs     db.JSON[[]string] `json:"redirect_uris" db:"redirect_uris"`
	MetadataDocument bool              `json:"metadata_document"`
	FetchedAt        *time.Time        `json:"fetched_at"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

func (OAuthClient) TableName() string {
	return "oauth_clients"
}

// OAuthGrant is a user's connection to an OAuth client. Its access tokens live in api_tokens, and it lasts while the
// client keeps refreshing them.
type OAuthGrant struct {
	ID            int64             `json:"id"`
	RequestID     string            `json:"-"`
	OAuthClientID int64             `json:"-" db:"oauth_client_id"`
	UserID        int64             `json:"-"`
	Scopes        db.JSON[[]string] `json:"scopes"`
	ExpiresAt     time.Time         `json:"expires_at"`
	LastUsedAt    *time.Time        `json:"last_used_at"`
	RevokedAt     *time.Time        `json:"revoked_at"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Client        *OAuthClient      `json:"-" model:"belongs_to,foreign_key=oauth_client_id"`
}

func (OAuthGrant) TableName() string {
	return "oauth_grants"
}

type OAuthSecretKind string

const (
	OAuthCode         OAuthSecretKind = "code"
	OAuthPKCE         OAuthSecretKind = "pkce"
	OAuthRefreshToken OAuthSecretKind = "refresh_token"
)

// OAuthSecret keeps the request behind an authorization code, its PKCE challenge or a refresh token, found by the
// secret's SHA-256 hash.
type OAuthSecret struct {
	ID              int64               `json:"id"`
	Kind            OAuthSecretKind     `json:"kind"`
	Signature       string              `json:"-"`
	RequestID       string              `json:"-"`
	OAuthClientID   int64               `json:"-" db:"oauth_client_id"`
	UserID          int64               `json:"-"`
	RequestedScopes db.JSON[[]string]   `json:"-"`
	GrantedScopes   db.JSON[[]string]   `json:"-"`
	Audience        db.JSON[[]string]   `json:"-"`
	Form            db.JSON[url.Values] `json:"-"`
	Active          bool                `json:"-" db:",default"`
	RequestedAt     time.Time           `json:"-"`
	ExpiresAt       time.Time           `json:"-"`
	CreatedAt       time.Time           `json:"-"`
	Client          *OAuthClient        `json:"-" model:"belongs_to,foreign_key=oauth_client_id"`
}

func (OAuthSecret) TableName() string {
	return "oauth_secrets"
}
