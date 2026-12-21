package feature_test

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

const oauthVerifier = "a-pkce-code-verifier-that-is-long-enough-for-s256-checks"

func oauthChallenge() string {
	sum := sha256.Sum256([]byte(oauthVerifier))

	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func registerOAuthClient(t *testing.T, client *laraveltest.Client, redirect string) string {
	t.Helper()
	res := client.PostJSON("/oauth/register", map[string]any{
		"client_name":                "Claude",
		"redirect_uris":              []string{redirect},
		"token_endpoint_auth_method": "client_secret_post",
	}).AssertCreated().AssertJSONPath("token_endpoint_auth_method", "none")

	var registered struct {
		ClientID string `json:"client_id"`
	}
	decode(t, res.Body, &registered)

	return registered.ClientID
}

func authorizeQuery(clientID, redirect string, extra url.Values) string {
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {clientID},
		"redirect_uri":          {redirect},
		"state":                 {"state-from-the-client"},
		"code_challenge":        {oauthChallenge()},
		"code_challenge_method": {"S256"},
	}
	for key, values := range extra {
		query[key] = values
	}

	return "/oauth/authorize?" + query.Encode()
}

// allowOAuth lets the client in as user and returns the query the client gets back.
func allowOAuth(t *testing.T, client *laraveltest.Client, user *models.User, path string) url.Values {
	t.Helper()
	res := client.ActingAs(user).WithoutRedirects().Post(path, nil).AssertFound()
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}

	return location.Query()
}

type oauthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
	TokenType    string `json:"token_type"`
}

func exchangeCode(t *testing.T, client *laraveltest.Client, clientID, redirect, code string) oauthTokens {
	t.Helper()
	res := client.Post("/oauth/token", url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirect},
		"client_id":     {clientID},
		"code_verifier": {oauthVerifier},
		"resource":      {oauthIssuer(t, client) + "/api/v1/mcp"},
	}).AssertOK()

	var tokens oauthTokens
	decode(t, res.Body, &tokens)

	return tokens
}

// oauthIssuer reads the issuer from the metadata, since requests carry the test client's host.
func oauthIssuer(t *testing.T, client *laraveltest.Client) string {
	t.Helper()
	var metadata struct {
		Issuer string `json:"issuer"`
	}
	decode(t, client.Get("/.well-known/oauth-authorization-server").AssertOK().Body, &metadata)

	return metadata.Issuer
}

func decode(t *testing.T, body string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), into); err != nil {
		t.Fatalf("decode %q: %v", body, err)
	}
}

func TestOAuthMetadataTellsClientsWhereToSignIn(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	base := oauthIssuer(t, client)
	mcp := base + "/api/v1/mcp"
	if strings.HasSuffix(base, "/") {
		t.Fatalf("issuer %q ends in a slash", base)
	}

	client.Get("/.well-known/oauth-authorization-server").AssertOK().
		AssertJSONPath("issuer", base).
		AssertJSONPath("authorization_endpoint", base+"/oauth/authorize").
		AssertJSONPath("token_endpoint", base+"/oauth/token").
		AssertJSONPath("registration_endpoint", base+"/oauth/register").
		AssertJSONPath("code_challenge_methods_supported", []any{"S256"}).
		AssertJSONPath("client_id_metadata_document_supported", true).
		AssertJSONPath("authorization_response_iss_parameter_supported", true)

	client.Get("/.well-known/oauth-protected-resource/api/v1/mcp").AssertOK().
		AssertJSONPath("resource", mcp).
		AssertJSONPath("authorization_servers", []any{base})
	client.Get("/.well-known/oauth-protected-resource").AssertOK().AssertJSONPath("resource", base)
	client.Get("/.well-known/oauth-protected-resource/api/v1/contacts").AssertNotFound()

	client.PostJSON("/api/v1/mcp", map[string]any{}).AssertUnauthorized().
		AssertHeaderContains("WWW-Authenticate", `resource_metadata="`+base+`/.well-known/oauth-protected-resource/api/v1/mcp"`)
	client.GetJSON("/api/v1/contacts").AssertUnauthorized().
		AssertHeaderContains("WWW-Authenticate", `resource_metadata="`+base+`/.well-known/oauth-protected-resource"`)
}

func TestMCPClientsConnectThroughOAuth(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	redirect := "http://127.0.0.1:33418/callback"
	clientID := registerOAuthClient(t, client, redirect)

	client.Get(authorizeQuery(clientID, redirect, nil)).AssertRedirect("/login")

	client.ActingAs(&user).Get(authorizeQuery(clientID, redirect, url.Values{"scope": {"contacts:read notes:write"}})).
		AssertOK().
		AssertInertia("Auth/Authorize").
		AssertProp("client.name", "Claude").
		AssertProp("client.redirect_host", "127.0.0.1:33418").
		AssertProp("can", []any{"Read contacts", "Add, edit and delete notes"})

	// Loopback redirects may use any port (RFC 8252).
	returned := allowOAuth(t, client, &user, authorizeQuery(clientID, "http://127.0.0.1:50123/callback", url.Values{"scope": {"contacts:read"}}))
	if returned.Get("state") != "state-from-the-client" || returned.Get("iss") != oauthIssuer(t, client) || returned.Get("code") == "" {
		t.Fatalf("returned %v", returned)
	}

	tokens := exchangeCode(t, client, clientID, "http://127.0.0.1:50123/callback", returned.Get("code"))
	if !strings.HasPrefix(tokens.AccessToken, models.TokenPrefix) || !strings.HasPrefix(tokens.RefreshToken, models.RefreshTokenPrefix) || tokens.ExpiresIn > 3600 || tokens.Scope != "contacts:read" {
		t.Fatalf("tokens %+v", tokens)
	}

	client.WithToken(tokens.AccessToken).GetJSON("/api/v1/contacts").AssertOK()
	client.WithToken(tokens.AccessToken).GetJSON("/api/v1/tasks").AssertForbidden().
		AssertHeaderContains("WWW-Authenticate", `error="insufficient_scope", scope="tasks:read"`)

	// A code works once. Using it again ends the connection it made.
	client.Post("/oauth/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {returned.Get("code")}, "client_id": {clientID},
		"redirect_uri": {"http://127.0.0.1:50123/callback"}, "code_verifier": {oauthVerifier},
	}).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
	client.WithToken(tokens.AccessToken).GetJSON("/api/v1/contacts").AssertUnauthorized()
}

func TestOAuthRefreshTokensRotate(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	redirect := "https://claude.ai/api/mcp/auth_callback"
	clientID := registerOAuthClient(t, client, redirect)
	returned := allowOAuth(t, client, &user, authorizeQuery(clientID, redirect, nil))
	first := exchangeCode(t, client, clientID, redirect, returned.Get("code"))
	if len(strings.Fields(first.Scope)) != len(models.Scopes) {
		t.Fatalf("a client that names no scopes got %q", first.Scope)
	}

	client.Travel(2 * time.Hour)
	client.WithToken(first.AccessToken).GetJSON("/api/v1/me").AssertUnauthorized()

	refresh := func(token string) *webtest.Response {
		return client.Post("/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {token}, "client_id": {clientID}})
	}
	res := refresh(first.RefreshToken).AssertOK()
	var second oauthTokens
	decode(t, res.Body, &second)
	client.WithToken(second.AccessToken).GetJSON("/api/v1/me").AssertOK()

	client.AssertDatabaseHas("oauth_grants", db.Values{"user_id": user.ID, "revoked_at": nil})
	refresh(first.RefreshToken).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
	client.WithToken(second.AccessToken).GetJSON("/api/v1/me").AssertUnauthorized()
	refresh(second.RefreshToken).AssertBadRequest()
	client.AssertDatabaseMissing("oauth_grants", db.Values{"user_id": user.ID, "revoked_at": nil})
}

func TestOAuthAuthorizeRefusesBadRequests(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	redirect := "https://claude.ai/api/mcp/auth_callback"
	clientID := registerOAuthClient(t, client, redirect)
	as := client.ActingAs(&user)

	as.Get(authorizeQuery("mcp_unknown", redirect, nil)).AssertBadRequest().
		AssertProp("message", `No app is registered with the client ID "mcp_unknown". Register the app again.`)
	as.Get(authorizeQuery(clientID, "https://evil.example.com/callback", nil)).AssertBadRequest()

	errorFor := func(path string) url.Values {
		t.Helper()
		res := as.WithoutRedirects().Get(path).AssertFound()
		location, err := url.Parse(res.Header.Get("Location"))
		if err != nil || !strings.HasPrefix(location.String(), redirect) {
			t.Fatalf("redirected to %v", location)
		}

		return location.Query()
	}
	noPKCE := errorFor(authorizeQuery(clientID, redirect, url.Values{"code_challenge": {""}, "code_challenge_method": {""}}))
	if noPKCE.Get("error") != "invalid_request" || noPKCE.Get("iss") == "" {
		t.Errorf("without PKCE got %v", noPKCE)
	}
	if got := errorFor(authorizeQuery(clientID, redirect, url.Values{"scope": {"contacts:delete"}})); got.Get("error") != "invalid_scope" {
		t.Errorf("unknown scope got %v", got)
	}
	if got := errorFor(authorizeQuery(clientID, redirect, url.Values{"resource": {"https://other.example.com/mcp"}})); got.Get("error") != "invalid_target" {
		t.Errorf("another server's resource got %v", got)
	}

	res := as.WithoutRedirects().Delete(authorizeQuery(clientID, redirect, nil)).AssertFound()
	denied, _ := url.Parse(res.Header.Get("Location"))
	if denied.Query().Get("error") != "access_denied" || denied.Query().Get("state") != "state-from-the-client" {
		t.Errorf("deny returned %v", denied)
	}
	client.AssertDatabaseCount("oauth_secrets", 0)
}

func TestOAuthClientRegistrationChecksRedirects(t *testing.T) {
	client := tests.New(t)
	setUp(client)

	client.PostJSON("/oauth/register", map[string]any{"client_name": "Tool", "redirect_uris": []string{"http://tool.example.com/callback"}}).
		AssertBadRequest().AssertJSONPath("error", "invalid_redirect_uri")
	client.PostJSON("/oauth/register", map[string]any{"client_name": "Tool", "redirect_uris": []string{"javascript:alert(1)"}}).
		AssertBadRequest().AssertJSONPath("error", "invalid_redirect_uri")
	client.PostJSON("/oauth/register", map[string]any{"redirect_uris": []string{"https://tool.example.com/callback"}}).
		AssertBadRequest().AssertJSONPath("error", "invalid_client_metadata")
	client.PostJSON("/oauth/register", map[string]any{"client_name": "Cursor", "redirect_uris": []string{"cursor://anysphere.cursor-mcp/oauth/callback"}}).
		AssertCreated()
}

func TestOAuthClientsCanUseMetadataDocuments(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)

	var document map[string]any
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(document)
	}))
	t.Cleanup(server.Close)
	services.From(client.Context()).ClientMetadata = server.Client()

	clientID := server.URL + "/oauth/client.json"
	redirect := "http://localhost:6274/oauth/callback"
	document = map[string]any{"client_id": clientID, "client_name": "Inspector", "redirect_uris": []string{redirect}}

	client.ActingAs(&user).Get(authorizeQuery(clientID, redirect, nil)).
		AssertOK().
		AssertProp("client.name", "Inspector").
		AssertProp("client.local_only", true)
	returned := allowOAuth(t, client, &user, authorizeQuery(clientID, redirect, nil))
	tokens := exchangeCode(t, client, clientID, redirect, returned.Get("code"))
	client.WithToken(tokens.AccessToken).GetJSON("/api/v1/me").AssertOK()

	document["client_id"] = server.URL + "/other.json"
	client.Travel(2 * time.Hour)
	client.ActingAs(&user).Get(authorizeQuery(clientID, redirect, nil)).AssertBadRequest().
		AssertInertia("Auth/AuthorizeFailed").
		AssertProp("message", "The client_id in the metadata document doesn't match the document's URL.")
}

func TestUsersDisconnectOAuthApps(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	redirect := "https://claude.ai/api/mcp/auth_callback"
	clientID := registerOAuthClient(t, client, redirect)
	returned := allowOAuth(t, client, &user, authorizeQuery(clientID, redirect, nil))
	tokens := exchangeCode(t, client, clientID, redirect, returned.Get("code"))

	grant, err := model.Query[models.OAuthGrant]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get("/account").AssertOK().
		AssertProp("connectedApps.0.name", "Claude").
		AssertPropMissing("connectedApps.1")

	client.ActingAs(&other).From("/account").Delete("/account/connected-apps/" + strconv.FormatInt(grant.ID, 10)).AssertNotFound()
	client.ActingAs(&user).From("/account").Delete("/account/connected-apps/"+strconv.FormatInt(grant.ID, 10)).
		AssertRedirect("/account").AssertFlash("toast.title", "Claude disconnected")

	client.WithToken(tokens.AccessToken).GetJSON("/api/v1/me").AssertUnauthorized()
	client.Post("/oauth/token", url.Values{"grant_type": {"refresh_token"}, "refresh_token": {tokens.RefreshToken}, "client_id": {clientID}}).
		AssertBadRequest()
	client.ActingAs(&user).Get("/account").AssertOK().AssertPropMissing("connectedApps.0")
}

func TestPruningDeletesEndedOAuthConnections(t *testing.T) {
	client := tests.New(t)
	setUp(client)
	user := client.Create(factories.User)
	redirect := "https://claude.ai/api/mcp/auth_callback"
	clientID := registerOAuthClient(t, client, redirect)
	returned := allowOAuth(t, client, &user, authorizeQuery(clientID, redirect, nil))
	exchangeCode(t, client, clientID, redirect, returned.Get("code"))
	registerOAuthClient(t, client, redirect)

	client.Travel(actions.OAuthRefreshTokenLife + time.Hour)
	if err := actions.PruneOAuth(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseCount("oauth_grants", 0)
	client.AssertDatabaseCount("oauth_secrets", 0)
	client.AssertDatabaseCount("api_tokens", 0)
	client.AssertDatabaseCount("oauth_clients", 0)
}
