// Package oauthmetadata serves the documents MCP clients read to find Waystation's OAuth server.
package oauthmetadata

import (
	"net/http"

	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Server is the authorization server metadata (RFC 8414).
func Server(r *web.Request) *web.Response {
	issuer := actions.OAuthIssuer(r)

	return web.JSON(map[string]any{
		"issuer":                                         issuer,
		"authorization_endpoint":                         urls.To(r, "/oauth/authorize"),
		"token_endpoint":                                 urls.To(r, "/oauth/token"),
		"registration_endpoint":                          urls.To(r, "/oauth/register"),
		"revocation_endpoint":                            urls.To(r, "/oauth/revoke"),
		"scopes_supported":                               models.Scopes,
		"response_types_supported":                       []string{"code"},
		"response_modes_supported":                       []string{"query"},
		"grant_types_supported":                          []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":               []string{"S256"},
		"token_endpoint_auth_methods_supported":          []string{"none"},
		"revocation_endpoint_auth_methods_supported":     []string{"none"},
		"client_id_metadata_document_supported":          true,
		"authorization_response_iss_parameter_supported": true,
	})
}

// Resource is the protected resource metadata (RFC 9728). The MCP server's path gets its own document, and the root
// one covers the whole app.
func Resource(r *web.Request) *web.Response {
	resource := actions.OAuthIssuer(r)
	if r.PathValue("resource") != "" {
		mcp, err := urls.Route(r, "api.mcp")
		if err != nil {
			return web.Fail(err)
		}
		if urls.To(r, "/"+r.PathValue("resource")) != mcp {
			return web.Abort(http.StatusNotFound)
		}
		resource = mcp
	}

	return web.JSON(map[string]any{
		"resource":                 resource,
		"resource_name":            "Waystation",
		"authorization_servers":    []string{actions.OAuthIssuer(r)},
		"scopes_supported":         models.Scopes,
		"bearer_methods_supported": []string{"header"},
	})
}
