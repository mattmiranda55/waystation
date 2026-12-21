// Package oauthtokens trades authorization codes and refresh tokens for access tokens.
package oauthtokens

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/ory/fosite"
	"go.laravel.com/db"

	"app/actions"
)

func Store(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	provider := actions.OAuthProvider(ctx)

	// Kept out of the transaction: a reused refresh token or code revokes its connection here and must stay revoked.
	request, err := provider.NewAccessRequest(ctx, r, &actions.OAuthSession{})
	if err == nil {
		err = actions.CheckOAuthResources(ctx, request)
	}
	if err != nil {
		writeError(ctx, w, provider, request, err)

		return
	}

	response, err := db.TransactionValue(ctx, func(ctx context.Context) (fosite.AccessResponder, error) {
		return provider.NewAccessResponse(ctx, request)
	})
	if err != nil {
		writeError(ctx, w, provider, request, err)

		return
	}

	provider.WriteAccessResponse(ctx, w, request, response)
}

func writeError(ctx context.Context, w http.ResponseWriter, provider fosite.OAuth2Provider, request fosite.AccessRequester, err error) {
	if fosite.ErrorToRFC6749Error(err).CodeField >= http.StatusInternalServerError {
		slog.ErrorContext(ctx, "OAuth token request failed", "error", err)
	}

	provider.WriteAccessError(ctx, w, request, err)
}
