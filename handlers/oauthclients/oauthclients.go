// Package oauthclients registers MCP clients that don't publish a client metadata document (RFC 7591).
package oauthclients

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"app/actions"
)

func Store(w http.ResponseWriter, r *http.Request) {
	var registration actions.OAuthClientRegistration
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&registration); err != nil {
		write(w, http.StatusBadRequest, map[string]any{"error": "invalid_client_metadata", "error_description": "The registration body isn't valid JSON."})

		return
	}

	client, err := actions.RegisterOAuthClient(r.Context(), registration)
	var problem *actions.OAuthClientProblem
	if errors.As(err, &problem) {
		write(w, http.StatusBadRequest, map[string]any{"error": problem.Code, "error_description": problem.Message})

		return
	}
	if err != nil {
		slog.ErrorContext(r.Context(), "OAuth client registration failed", "error", err)
		write(w, http.StatusInternalServerError, map[string]any{"error": "server_error"})

		return
	}

	write(w, http.StatusCreated, map[string]any{
		"client_id":                  client.ClientID,
		"client_id_issued_at":        client.CreatedAt.Unix(),
		"client_name":                client.Name,
		"redirect_uris":              client.RedirectURIs.V,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
		"token_endpoint_auth_method": "none",
	})
}

func write(w http.ResponseWriter, status int, body map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
