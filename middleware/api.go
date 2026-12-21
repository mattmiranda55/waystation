package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

// Authenticate signs in the user behind the request's bearer token and keeps the token for scope checks.
type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	token, err := activeToken(r)
	if err != nil {
		return web.Fail(err)
	}
	if token == nil {
		return unauthenticated(r)
	}

	if err := markUsed(r, token); err != nil {
		return web.Fail(err)
	}

	r = r.WithContext(context.WithValue(r.Context(), tokenKey{}, token))

	return auth.Via(func(*web.Request) (*models.User, error) {
		return token.User, nil
	}).Handle(r, next)
}

// unauthenticated points OAuth clients at the metadata that says where to sign in (RFC 9728).
func unauthenticated(r *web.Request) *web.Response {
	metadata := urls.To(r, "/.well-known/oauth-protected-resource")
	if mcp, err := urls.Route(r, "api.mcp"); err == nil && strings.TrimSuffix(urls.To(r, r.URL.Path), "/") == mcp {
		metadata += r.URL.Path
	}

	return web.Fail(auth.ErrUnauthenticated).
		WithHeader("WWW-Authenticate", fmt.Sprintf(`Bearer resource_metadata="%s", scope="%s"`, metadata, strings.Join(models.Scopes, " ")))
}

// LeadSourceKey lets in the API lead source whose key the request carries as its bearer token.
type LeadSourceKey struct{}

type leadSourceKey struct{}

func (LeadSourceKey) Handle(r *web.Request, next web.Next) *web.Response {
	source, err := model.Query[models.LeadSource]().
		WhereEq("kind", models.APISource).
		WhereEq("key_hash", models.HashToken(r.BearerToken())).
		WhereNull("deleted_at").
		First(r)
	if db.IsNotFound(err) {
		return web.Fail(auth.ErrUnauthenticated)
	}
	if err != nil {
		return web.Fail(err)
	}

	return next(r.WithContext(context.WithValue(r.Context(), leadSourceKey{}, &source)))
}

// LeadSource is the API lead source LeadSourceKey let in.
func LeadSource(r *web.Request) *models.LeadSource {
	return r.Context().Value(leadSourceKey{}).(*models.LeadSource)
}

// RequireScope rejects tokens that lack any of its scopes.
type RequireScope struct {
	Scopes []string
}

func Scope(scopes ...string) RequireScope {
	return RequireScope{Scopes: scopes}
}

func (m RequireScope) Handle(r *web.Request, next web.Next) *web.Response {
	token := Token(r)
	if token == nil {
		return web.Fail(auth.ErrUnauthenticated)
	}

	for _, scope := range m.Scopes {
		if !token.HasScope(scope) {
			return web.Abortf(http.StatusForbidden, "This token doesn't have the %s scope.", scope).
				WithHeader("WWW-Authenticate", fmt.Sprintf(`Bearer error="insufficient_scope", scope="%s"`, strings.Join(m.Scopes, " ")))
		}
	}

	return next(r)
}

func Token(ctx context.Context) *models.APIToken {
	token, _ := ctx.Value(tokenKey{}).(*models.APIToken)

	return token
}

type tokenKey struct{}

func activeToken(r *web.Request) (*models.APIToken, error) {
	secret := r.BearerToken()
	if secret == "" {
		return nil, nil
	}

	token, err := model.Query[models.APIToken]().
		With("user").
		WhereEq("token_hash", models.HashToken(secret)).
		WhereNull("revoked_at").
		First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if token.IsExpired(date.Now(r)) || token.User.Status != models.Active {
		return nil, nil
	}

	return &token, nil
}

func markUsed(ctx context.Context, token *models.APIToken) error {
	now := date.Now(ctx)
	if token.LastUsedAt != nil && now.Sub(*token.LastUsedAt) < time.Minute {
		return nil
	}

	if _, err := model.Query[models.APIToken]().WhereEq("id", token.ID).Update(ctx, db.Values{"last_used_at": now}); err != nil {
		return err
	}
	if token.OAuthGrantID == nil {
		return nil
	}

	_, err := model.Query[models.OAuthGrant]().WhereEq("id", *token.OAuthGrantID).Update(ctx, db.Values{"last_used_at": now})

	return err
}
