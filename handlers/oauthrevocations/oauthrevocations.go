// Package oauthrevocations lets a client end its own connection (RFC 7009).
package oauthrevocations

import (
	"log/slog"
	"net/http"

	"github.com/ory/fosite"

	"app/actions"
)

func Store(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	provider := actions.OAuthProvider(ctx)

	err := provider.NewRevocationRequest(ctx, r)
	if err != nil && fosite.ErrorToRFC6749Error(err).CodeField >= http.StatusInternalServerError {
		slog.ErrorContext(ctx, "OAuth revocation failed", "error", err)
	}

	provider.WriteRevocationResponse(ctx, w, err)
}
