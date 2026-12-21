package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const (
	clientMetadataLife    = time.Hour
	clientMetadataMaxSize = 64 << 10
	maxRedirectURIs       = 10
)

// OAuthClientProblem is why Waystation won't accept a client. Code is the OAuth error code, and the message is written
// for the client's developer.
type OAuthClientProblem struct {
	Code    string
	Message string
}

func (p *OAuthClientProblem) Error() string {
	return p.Message
}

func clientProblem(code, format string, args ...any) *OAuthClientProblem {
	return &OAuthClientProblem{Code: code, Message: fmt.Sprintf(format, args...)}
}

// FindOAuthClient finds a registered client, or fetches the metadata document a URL client ID points at.
func FindOAuthClient(ctx context.Context, clientID string) (models.OAuthClient, error) {
	client, err := model.Query[models.OAuthClient]().WhereEq("client_id", clientID).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return client, err
	}

	if !strings.HasPrefix(clientID, "https://") {
		if err != nil {
			return client, clientProblem("invalid_client", "No app is registered with the client ID %q. Register the app again.", clientID)
		}

		return client, nil
	}

	now := date.Now(ctx)
	if err == nil && client.FetchedAt != nil && now.Sub(*client.FetchedAt) < clientMetadataLife {
		return client, nil
	}

	name, redirectURIs, problem := fetchClientMetadata(ctx, clientID)
	if problem != nil {
		return client, problem
	}

	if err == nil {
		err = model.Update(ctx, &client, db.Values{"name": name, "redirect_uris": db.NewJSON(redirectURIs), "fetched_at": now})

		return client, err
	}

	client = models.OAuthClient{
		ClientID:         clientID,
		Name:             name,
		RedirectURIs:     db.NewJSON(redirectURIs),
		MetadataDocument: true,
		FetchedAt:        &now,
	}

	return client, model.Create(ctx, &client)
}

func fetchClientMetadata(ctx context.Context, clientID string) (string, []string, *OAuthClientProblem) {
	address, err := url.Parse(clientID)
	if err != nil || address.Host == "" || address.User != nil || address.Fragment != "" || strings.Trim(address.Path, "/") == "" || slices.Contains(strings.Split(address.Path, "/"), "..") {
		return "", nil, clientProblem("invalid_client", "A client ID URL needs https and a path, such as https://app.example.com/oauth/client.json.")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, clientID, nil)
	if err != nil {
		return "", nil, clientProblem("invalid_client", "Waystation can't fetch %s: %v", clientID, err)
	}
	request.Header.Set("Accept", "application/json")

	response, err := services.From(ctx).ClientMetadata.Do(request)
	if err != nil {
		return "", nil, clientProblem("invalid_client", "Waystation couldn't fetch the client metadata document: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return "", nil, clientProblem("invalid_client", "The client metadata document at %s returned HTTP %d.", clientID, response.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, clientMetadataMaxSize+1))
	if err != nil {
		return "", nil, clientProblem("invalid_client", "Waystation couldn't read the client metadata document: %v", err)
	}
	if len(body) > clientMetadataMaxSize {
		return "", nil, clientProblem("invalid_client", "The client metadata document is larger than 64 KB.")
	}

	var document struct {
		ClientID                string   `json:"client_id"`
		ClientName              string   `json:"client_name"`
		RedirectURIs            []string `json:"redirect_uris"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	}
	if err := json.Unmarshal(body, &document); err != nil {
		return "", nil, clientProblem("invalid_client", "The client metadata document isn't valid JSON.")
	}
	if document.ClientID != clientID {
		return "", nil, clientProblem("invalid_client", "The client_id in the metadata document doesn't match the document's URL.")
	}
	if document.TokenEndpointAuthMethod != "" && document.TokenEndpointAuthMethod != "none" {
		return "", nil, clientProblem("invalid_client", "Waystation only takes public clients. Set token_endpoint_auth_method to none.")
	}

	name, problem := clientName(document.ClientName)
	if problem != nil {
		problem.Code = "invalid_client"

		return "", nil, problem
	}
	if problem := checkRedirectURIs(document.RedirectURIs); problem != nil {
		problem.Code = "invalid_client"

		return "", nil, problem
	}

	return name, document.RedirectURIs, nil
}

// OAuthClientRegistration is a dynamic client registration request (RFC 7591).
type OAuthClientRegistration struct {
	ClientName    string   `json:"client_name"`
	RedirectURIs  []string `json:"redirect_uris"`
	GrantTypes    []string `json:"grant_types"`
	ResponseTypes []string `json:"response_types"`
}

// RegisterOAuthClient registers a public client. Any token_endpoint_auth_method it asks for becomes none.
func RegisterOAuthClient(ctx context.Context, registration OAuthClientRegistration) (models.OAuthClient, error) {
	name, problem := clientName(registration.ClientName)
	if problem != nil {
		return models.OAuthClient{}, problem
	}
	if problem := checkRedirectURIs(registration.RedirectURIs); problem != nil {
		return models.OAuthClient{}, problem
	}
	for _, grantType := range registration.GrantTypes {
		if grantType != "authorization_code" && grantType != "refresh_token" {
			return models.OAuthClient{}, clientProblem("invalid_client_metadata", "Waystation only supports the authorization_code and refresh_token grant types.")
		}
	}
	for _, responseType := range registration.ResponseTypes {
		if responseType != "code" {
			return models.OAuthClient{}, clientProblem("invalid_client_metadata", "Waystation only supports the code response type.")
		}
	}

	id := make([]byte, 16)
	_, _ = rand.Read(id)
	client := models.OAuthClient{
		ClientID:     "mcp_" + hex.EncodeToString(id),
		Name:         name,
		RedirectURIs: db.NewJSON(registration.RedirectURIs),
	}

	return client, model.Create(ctx, &client)
}

func clientName(name string) (string, *OAuthClientProblem) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", clientProblem("invalid_client_metadata", "Waystation needs a client_name to show people when they connect the app.")
	}
	if len([]rune(name)) > 200 {
		return "", clientProblem("invalid_client_metadata", "The client_name is longer than 200 characters.")
	}

	return name, nil
}

// checkRedirectURIs accepts https, http on a loopback host, and the custom schemes desktop apps register (RFC 8252).
func checkRedirectURIs(uris []string) *OAuthClientProblem {
	if len(uris) == 0 {
		return clientProblem("invalid_redirect_uri", "Register at least one redirect URI.")
	}
	if len(uris) > maxRedirectURIs {
		return clientProblem("invalid_redirect_uri", "Register at most %d redirect URIs.", maxRedirectURIs)
	}

	for _, uri := range uris {
		parsed, err := url.Parse(uri)
		if err != nil || !parsed.IsAbs() || parsed.Fragment != "" {
			return clientProblem("invalid_redirect_uri", "%s isn't an absolute URI without a fragment.", uri)
		}

		switch strings.ToLower(parsed.Scheme) {
		case "https":
			if parsed.Host == "" {
				return clientProblem("invalid_redirect_uri", "%s has no host.", uri)
			}
		case "http":
			if !IsLoopbackRedirect(parsed) {
				return clientProblem("invalid_redirect_uri", "%s uses http. Use https, or http on localhost.", uri)
			}
		case "javascript", "data", "file", "vbscript", "blob", "about":
			return clientProblem("invalid_redirect_uri", "%s can't be a redirect URI.", uri)
		}
	}

	return nil
}

// IsLoopbackRedirect reports whether a redirect goes back to a program on the user's own computer.
func IsLoopbackRedirect(uri *url.URL) bool {
	host := uri.Hostname()

	return uri.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1")
}
