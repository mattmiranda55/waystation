// Package oauthauthorizations asks the signed-in user whether to let an MCP client in, then sends them back to it.
package oauthauthorizations

import (
	"errors"
	"net/http"
	"net/url"
	"slices"

	"github.com/ory/fosite"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	request, err := authorizeRequest(r)
	if err != nil {
		return refuse(r, request, err)
	}

	client, err := actions.FindOAuthClient(r, request.GetClient().GetID())
	if err != nil {
		return web.Fail(err)
	}
	settings, err := model.Query[models.Settings]().First(r)
	if err != nil {
		return web.Fail(err)
	}

	var can []string
	cannot := slices.Clone(actions.OAuthCannot)
	for _, scope := range models.Scopes {
		if request.GetRequestedScopes().Has(scope) {
			can = append(can, models.ScopeLabels[scope])
		} else {
			cannot = append(cannot, models.ScopeLabels[scope])
		}
	}

	redirect := request.GetRedirectURI()
	returnsTo := redirect.Host
	if redirect.Scheme != "http" && redirect.Scheme != "https" {
		returnsTo = redirect.Scheme + "://" + redirect.Host
	}

	return inertia.Render("Auth/Authorize", inertia.Props{
		"organization": settings.OrganizationName,
		"client": map[string]any{
			"name":          client.Name,
			"redirect_host": returnsTo,
			// A metadata document proves the app's domain, but any program can listen on localhost.
			"local_only": client.MetadataDocument && onlyLoopback(client.RedirectURIs.V),
		},
		"can":    can,
		"cannot": cannot,
	})
}

// Store lets the client in with the scopes it asked for and sends the user back with a code.
func Store(r *web.Request) *web.Response {
	provider := actions.OAuthProvider(r)
	request, err := authorizeRequest(r)
	if err != nil {
		return refuse(r, request, err)
	}

	for _, scope := range request.GetRequestedScopes() {
		if slices.Contains(models.Scopes, scope) {
			request.GrantScope(scope)
		}
	}
	for _, resource := range request.GetRequestedAudience() {
		request.GrantAudience(resource)
	}

	response, err := provider.NewAuthorizeResponse(r, request, &actions.OAuthSession{UserID: models.CurrentUser(r).ID})
	if err != nil {
		return refuse(r, request, err)
	}

	target := request.GetRedirectURI()
	query := target.Query()
	for key := range response.GetParameters() {
		query.Set(key, response.GetParameters().Get(key))
	}
	query.Set("iss", actions.OAuthIssuer(r))
	target.RawQuery = query.Encode()

	return inertia.Location(target.String())
}

// Destroy turns the client away.
func Destroy(r *web.Request) *web.Response {
	request, err := authorizeRequest(r)
	if err != nil {
		return refuse(r, request, err)
	}

	return refuse(r, request, fosite.ErrAccessDenied.WithHint("The user denied access."))
}

func authorizeRequest(r *web.Request) (fosite.AuthorizeRequester, error) {
	request, err := actions.OAuthProvider(r).NewAuthorizeRequest(r, r.Request)
	if err != nil {
		return request, err
	}
	// Fosite checks PKCE when it issues the code. Checking here too keeps the consent screen from showing first.
	if request.GetRequestForm().Get("code_challenge") == "" || request.GetRequestForm().Get("code_challenge_method") != "S256" {
		return request, fosite.ErrInvalidRequest.WithHint("Send a code_challenge with code_challenge_method S256.")
	}
	if err := actions.CheckOAuthResources(r, request); err != nil {
		return request, err
	}
	// A client that names no scopes gets the ones the metadata lists, as a client that reads it would ask for.
	if len(request.GetRequestedScopes()) == 0 {
		request.SetRequestedScopes(models.Scopes)
	}

	return request, nil
}

// refuse sends an error back to the client when its redirect URI checked out, or shows it here when it didn't.
func refuse(r *web.Request, request fosite.AuthorizeRequester, err error) *web.Response {
	rfcErr := fosite.ErrorToRFC6749Error(err)

	if request != nil && request.IsRedirectURIValid() {
		target := request.GetRedirectURI()
		query := target.Query()
		for key, values := range rfcErr.ToValues() {
			query[key] = values
		}
		if request.GetState() != "" {
			query.Set("state", request.GetState())
		}
		query.Set("iss", actions.OAuthIssuer(r))
		target.RawQuery = query.Encode()

		return inertia.Location(target.String())
	}

	message := rfcErr.GetDescription()
	var problem *actions.OAuthClientProblem
	if errors.As(err, &problem) {
		message = problem.Message
	}

	return inertia.Render("Auth/AuthorizeFailed", inertia.Props{"message": message}).WithStatus(http.StatusBadRequest)
}

func onlyLoopback(uris []string) bool {
	for _, uri := range uris {
		parsed, err := url.Parse(uri)
		if err != nil || !actions.IsLoopbackRedirect(parsed) {
			return false
		}
	}

	return true
}
