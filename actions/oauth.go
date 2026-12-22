package actions

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/ory/fosite"
	"github.com/ory/fosite/compose"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
)

const (
	OAuthAccessTokenLife  = time.Hour
	OAuthRefreshTokenLife = 90 * 24 * time.Hour
	oauthCodeLife         = 10 * time.Minute
)

// OAuthCannot lists what no OAuth token can do, whatever scopes it has, because the API has no endpoints for it.
var OAuthCannot = []string{"Send or schedule broadcasts", "Start drip campaigns", "Enroll contacts in sequences"}

// OAuthIssuer is the authorization server's issuer identifier, which clients compare with the iss they get back.
func OAuthIssuer(ctx context.Context) string {
	return strings.TrimSuffix(urls.To(ctx, "/"), "/")
}

// OAuthResources are the resource indicators a client may ask for: the MCP server, the API and the whole app.
func OAuthResources(ctx context.Context) ([]string, error) {
	mcp, err := urls.Route(ctx, "api.mcp")
	if err != nil {
		return nil, err
	}

	return []string{mcp, urls.To(ctx, "/api/v1"), OAuthIssuer(ctx)}, nil
}

// CheckOAuthResources accepts resource indicators (RFC 8707) that name this server and asks for them as the token's
// audience.
func CheckOAuthResources(ctx context.Context, request fosite.Requester) error {
	allowed, err := OAuthResources(ctx)
	if err != nil {
		return err
	}

	audience := fosite.Arguments{}
	for _, resource := range request.GetRequestForm()["resource"] {
		match := slices.IndexFunc(allowed, func(served string) bool { return sameResource(served, resource) })
		if match < 0 {
			return &fosite.RFC6749Error{
				ErrorField:       "invalid_target",
				DescriptionField: "The requested resource isn't served by this authorization server.",
				HintField:        fmt.Sprintf("Use %s for the MCP server.", allowed[0]),
				CodeField:        http.StatusBadRequest,
			}
		}
		audience = append(audience, allowed[match])
	}
	request.SetRequestedAudience(audience)

	return nil
}

func sameResource(served, requested string) bool {
	a, errA := url.Parse(served)
	b, errB := url.Parse(requested)

	return errA == nil && errB == nil &&
		strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Host, b.Host) &&
		strings.TrimSuffix(a.Path, "/") == strings.TrimSuffix(b.Path, "/") &&
		b.RawQuery == "" && b.Fragment == ""
}

// OAuthProvider is Waystation's authorization server: the code flow with PKCE, rotating refresh tokens and revocation.
func OAuthProvider(ctx context.Context) fosite.OAuth2Provider {
	config := &fosite.Config{
		AccessTokenLifespan:   OAuthAccessTokenLife,
		RefreshTokenLifespan:  OAuthRefreshTokenLife,
		AuthorizeCodeLifespan: oauthCodeLife,
		EnforcePKCE:           true,
		// Every client gets a refresh token, without asking for offline_access.
		RefreshTokenScopes:       []string{},
		ScopeStrategy:            fosite.ExactScopeStrategy,
		AudienceMatchingStrategy: fosite.ExactAudienceMatchingStrategy,
		// OAuth 2.1 leaves state optional because PKCE already ties the code to the client.
		MinParameterEntropy: -1,
		TokenURL:            urls.To(ctx, "/oauth/token"),
	}

	return compose.Compose(config, oauthStore{}, oauthTokens{},
		compose.OAuth2AuthorizeExplicitFactory,
		compose.OAuth2RefreshTokenGrantFactory,
		compose.OAuth2TokenRevocationFactory,
		compose.OAuth2PKCEFactory,
	)
}

// OAuthSession carries the signed-in user through fosite's flows.
type OAuthSession struct {
	UserID    int64
	ExpiresAt map[fosite.TokenType]time.Time
}

func (s *OAuthSession) SetExpiresAt(kind fosite.TokenType, at time.Time) {
	if s.ExpiresAt == nil {
		s.ExpiresAt = map[fosite.TokenType]time.Time{}
	}
	s.ExpiresAt[kind] = at
}

func (s *OAuthSession) GetExpiresAt(kind fosite.TokenType) time.Time {
	return s.ExpiresAt[kind]
}

func (s *OAuthSession) GetUsername() string {
	return ""
}

func (s *OAuthSession) GetSubject() string {
	return ""
}

func (s *OAuthSession) Clone() fosite.Session {
	return &OAuthSession{UserID: s.UserID, ExpiresAt: maps.Clone(s.ExpiresAt)}
}

// oauthTokens makes opaque tokens. Only their SHA-256 hashes are stored, so access tokens fit the api_tokens table.
type oauthTokens struct{}

func (oauthTokens) AccessTokenSignature(_ context.Context, token string) string {
	return models.HashToken(token)
}

func (oauthTokens) GenerateAccessToken(context.Context, fosite.Requester) (string, string, error) {
	token := models.NewTokenSecret()

	return token, models.HashToken(token), nil
}

func (oauthTokens) ValidateAccessToken(ctx context.Context, request fosite.Requester, _ string) error {
	return unexpired(ctx, request, fosite.AccessToken)
}

func (oauthTokens) RefreshTokenSignature(_ context.Context, token string) string {
	return models.HashToken(token)
}

func (oauthTokens) GenerateRefreshToken(context.Context, fosite.Requester) (string, string, error) {
	token := models.NewSecret(models.RefreshTokenPrefix)

	return token, models.HashToken(token), nil
}

func (oauthTokens) ValidateRefreshToken(ctx context.Context, request fosite.Requester, _ string) error {
	return unexpired(ctx, request, fosite.RefreshToken)
}

func (oauthTokens) AuthorizeCodeSignature(_ context.Context, code string) string {
	return models.HashToken(code)
}

func (oauthTokens) GenerateAuthorizeCode(context.Context, fosite.Requester) (string, string, error) {
	code := models.NewSecret("")

	return code, models.HashToken(code), nil
}

func (oauthTokens) ValidateAuthorizeCode(ctx context.Context, request fosite.Requester, _ string) error {
	return unexpired(ctx, request, fosite.AuthorizeCode)
}

func unexpired(ctx context.Context, request fosite.Requester, kind fosite.TokenType) error {
	expires := request.GetSession().GetExpiresAt(kind)
	if !expires.IsZero() && !expires.After(date.Now(ctx)) {
		return fosite.ErrTokenExpired.WithHintf("The %s expired.", strings.ReplaceAll(string(kind), "_", " "))
	}

	return nil
}

// oauthStore keeps fosite's requests. Codes, PKCE challenges and refresh tokens go in oauth_secrets, and access
// tokens go in api_tokens so the API's bearer check finds them.
type oauthStore struct{}

func (oauthStore) GetClient(ctx context.Context, id string) (fosite.Client, error) {
	client, err := FindOAuthClient(ctx, id)
	if err != nil {
		return nil, err
	}

	return fositeClient(ctx, client)
}

func (oauthStore) ClientAssertionJWTValid(context.Context, string) error {
	return errors.New("oauth: Waystation doesn't take client assertions")
}

func (oauthStore) SetClientAssertionJWT(context.Context, string, time.Time) error {
	return errors.New("oauth: Waystation doesn't take client assertions")
}

func fositeClient(ctx context.Context, client models.OAuthClient) (fosite.Client, error) {
	resources, err := OAuthResources(ctx)
	if err != nil {
		return nil, err
	}

	return &fosite.DefaultClient{
		ID:            client.ClientID,
		RedirectURIs:  client.RedirectURIs.V,
		GrantTypes:    []string{"authorization_code", "refresh_token"},
		ResponseTypes: []string{"code"},
		Scopes:        append(slices.Clone(models.Scopes), "offline_access"),
		Audience:      resources,
		Public:        true,
	}, nil
}

func (s oauthStore) CreateAuthorizeCodeSession(ctx context.Context, signature string, request fosite.Requester) error {
	return s.createSecret(ctx, models.OAuthCode, signature, request, fosite.AuthorizeCode)
}

func (s oauthStore) GetAuthorizeCodeSession(ctx context.Context, signature string, session fosite.Session) (fosite.Requester, error) {
	request, active, err := s.findSecret(ctx, models.OAuthCode, signature, session, fosite.AuthorizeCode)
	if err == nil && !active {
		return request, fosite.ErrInvalidatedAuthorizeCode
	}

	return request, err
}

func (oauthStore) InvalidateAuthorizeCodeSession(ctx context.Context, signature string) error {
	used, err := deactivateSecrets(ctx, model.Query[models.OAuthSecret]().WhereEq("kind", models.OAuthCode).WhereEq("signature", signature))
	if err == nil && used == 0 {
		return fosite.ErrInvalidatedAuthorizeCode
	}

	return err
}

func (s oauthStore) CreatePKCERequestSession(ctx context.Context, signature string, request fosite.Requester) error {
	return s.createSecret(ctx, models.OAuthPKCE, signature, request, fosite.AuthorizeCode)
}

func (s oauthStore) GetPKCERequestSession(ctx context.Context, signature string, session fosite.Session) (fosite.Requester, error) {
	request, _, err := s.findSecret(ctx, models.OAuthPKCE, signature, session, fosite.AuthorizeCode)

	return request, err
}

func (oauthStore) DeletePKCERequestSession(ctx context.Context, signature string) error {
	_, err := model.Query[models.OAuthSecret]().WhereEq("kind", models.OAuthPKCE).WhereEq("signature", signature).Delete(ctx)

	return err
}

func (oauthStore) CreateAccessTokenSession(ctx context.Context, signature string, request fosite.Requester) error {
	grant, client, err := ensureGrant(ctx, request)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.APIToken{
		UserID:       grant.UserID,
		Kind:         models.OAuthToken,
		Name:         client.Name,
		TokenHash:    signature,
		Scopes:       new(db.NewJSON(scopesOf(request.GetGrantedScopes()))),
		ExpiresAt:    new(expiresAt(ctx, fosite.AccessToken)),
		OAuthGrantID: &grant.ID,
	})
}

func (oauthStore) GetAccessTokenSession(ctx context.Context, signature string, session fosite.Session) (fosite.Requester, error) {
	token, err := model.Query[models.APIToken]().WhereEq("kind", models.OAuthToken).WhereEq("token_hash", signature).First(ctx)
	if db.IsNotFound(err) {
		return nil, fosite.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	grant, err := model.Query[models.OAuthGrant]().With("client").Find(ctx, *token.OAuthGrantID)
	if err != nil {
		return nil, err
	}
	client, err := fositeClient(ctx, *grant.Client)
	if err != nil {
		return nil, err
	}

	if session == nil {
		session = &OAuthSession{}
	}
	session.(*OAuthSession).UserID = token.UserID
	session.SetExpiresAt(fosite.AccessToken, *token.ExpiresAt)

	request := &fosite.Request{
		ID:           grant.RequestID,
		RequestedAt:  token.CreatedAt,
		Client:       client,
		GrantedScope: token.Scopes.V,
		Form:         url.Values{},
		Session:      session,
	}
	if token.RevokedAt != nil {
		return request, fosite.ErrInactiveToken
	}

	return request, nil
}

func (oauthStore) DeleteAccessTokenSession(ctx context.Context, signature string) error {
	_, err := model.Query[models.APIToken]().
		WhereEq("kind", models.OAuthToken).
		WhereEq("token_hash", signature).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": date.Now(ctx)})

	return err
}

func (s oauthStore) CreateRefreshTokenSession(ctx context.Context, signature string, _ string, request fosite.Requester) error {
	grant, _, err := ensureGrant(ctx, request)
	if err != nil {
		return err
	}

	if _, err := model.Query[models.OAuthGrant]().WhereEq("id", grant.ID).Update(ctx, db.Values{"expires_at": expiresAt(ctx, fosite.RefreshToken)}); err != nil {
		return err
	}

	return s.createSecret(ctx, models.OAuthRefreshToken, signature, request, fosite.RefreshToken)
}

func (s oauthStore) GetRefreshTokenSession(ctx context.Context, signature string, session fosite.Session) (fosite.Requester, error) {
	request, active, err := s.findSecret(ctx, models.OAuthRefreshToken, signature, session, fosite.RefreshToken)
	if err == nil && !active {
		return request, fosite.ErrInactiveToken
	}

	return request, err
}

func (oauthStore) DeleteRefreshTokenSession(ctx context.Context, signature string) error {
	_, err := model.Query[models.OAuthSecret]().WhereEq("kind", models.OAuthRefreshToken).WhereEq("signature", signature).Delete(ctx)

	return err
}

// RotateRefreshToken retires the used refresh token, keeping its row so a second use is caught as reuse.
func (s oauthStore) RotateRefreshToken(ctx context.Context, requestID string, signature string) error {
	used, err := deactivateSecrets(ctx, model.Query[models.OAuthSecret]().WhereEq("kind", models.OAuthRefreshToken).WhereEq("signature", signature))
	if err != nil {
		return err
	}
	if used == 0 {
		return fosite.ErrInactiveToken
	}

	return s.RevokeAccessToken(ctx, requestID)
}

// RevokeRefreshToken ends the whole connection. Fosite calls it when a client revokes a token, or when a used code or
// refresh token comes back.
func (oauthStore) RevokeRefreshToken(ctx context.Context, requestID string) error {
	if _, err := deactivateSecrets(ctx, model.Query[models.OAuthSecret]().WhereEq("kind", models.OAuthRefreshToken).WhereEq("request_id", requestID)); err != nil {
		return err
	}

	_, err := model.Query[models.OAuthGrant]().
		WhereEq("request_id", requestID).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": date.Now(ctx)})

	return err
}

func (oauthStore) RevokeAccessToken(ctx context.Context, requestID string) error {
	_, err := model.Query[models.APIToken]().
		WhereIn("oauth_grant_id", db.Table("oauth_grants").Select("id").WhereEq("request_id", requestID)).
		WhereNull("revoked_at").
		Update(ctx, db.Values{"revoked_at": date.Now(ctx)})

	return err
}

func (oauthStore) createSecret(ctx context.Context, kind models.OAuthSecretKind, signature string, request fosite.Requester, expiry fosite.TokenType) error {
	client, err := FindOAuthClient(ctx, request.GetClient().GetID())
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.OAuthSecret{
		Kind:            kind,
		Signature:       signature,
		RequestID:       request.GetID(),
		OAuthClientID:   client.ID,
		UserID:          request.GetSession().(*OAuthSession).UserID,
		RequestedScopes: db.NewJSON(scopesOf(request.GetRequestedScopes())),
		GrantedScopes:   db.NewJSON(scopesOf(request.GetGrantedScopes())),
		Audience:        db.NewJSON(scopesOf(request.GetGrantedAudience())),
		Form:            db.NewJSON(request.GetRequestForm()),
		RequestedAt:     request.GetRequestedAt(),
		ExpiresAt:       expiresAt(ctx, expiry),
	})
}

// expiresAt matches the lifetimes fosite gives, on the app's clock, which the API's bearer check also reads.
func expiresAt(ctx context.Context, kind fosite.TokenType) time.Time {
	lives := map[fosite.TokenType]time.Duration{
		fosite.AccessToken:   OAuthAccessTokenLife,
		fosite.RefreshToken:  OAuthRefreshTokenLife,
		fosite.AuthorizeCode: oauthCodeLife,
	}

	return date.Now(ctx).Add(lives[kind])
}

func (oauthStore) findSecret(ctx context.Context, kind models.OAuthSecretKind, signature string, session fosite.Session, expiry fosite.TokenType) (fosite.Requester, bool, error) {
	secret, err := model.Query[models.OAuthSecret]().With("client").WhereEq("kind", kind).WhereEq("signature", signature).First(ctx)
	if db.IsNotFound(err) {
		return nil, false, fosite.ErrNotFound
	}
	if err != nil {
		return nil, false, err
	}

	client, err := fositeClient(ctx, *secret.Client)
	if err != nil {
		return nil, false, err
	}

	// Fosite's revocation handler reads stored requests without a session of its own.
	if session == nil {
		session = &OAuthSession{}
	}
	session.(*OAuthSession).UserID = secret.UserID
	session.SetExpiresAt(expiry, secret.ExpiresAt)

	return &fosite.Request{
		ID:                secret.RequestID,
		RequestedAt:       secret.RequestedAt,
		Client:            client,
		RequestedScope:    secret.RequestedScopes.V,
		GrantedScope:      secret.GrantedScopes.V,
		RequestedAudience: secret.Audience.V,
		GrantedAudience:   secret.Audience.V,
		Form:              secret.Form.V,
		Session:           session,
	}, secret.Active, nil
}

// deactivateSecrets returns how many secrets were still active, so of two requests with the same one only the first wins.
func deactivateSecrets(ctx context.Context, query *model.Builder[models.OAuthSecret]) (int64, error) {
	return query.WhereEq("active", true).Update(ctx, db.Values{"active": false})
}

// ensureGrant finds the connection for a request, making it when the client first trades its code for tokens.
func ensureGrant(ctx context.Context, request fosite.Requester) (models.OAuthGrant, models.OAuthClient, error) {
	client, err := FindOAuthClient(ctx, request.GetClient().GetID())
	if err != nil {
		return models.OAuthGrant{}, client, err
	}

	grant, err := model.Query[models.OAuthGrant]().WhereEq("request_id", request.GetID()).First(ctx)
	if err == nil || !db.IsNotFound(err) {
		return grant, client, err
	}

	grant = models.OAuthGrant{
		RequestID:     request.GetID(),
		OAuthClientID: client.ID,
		UserID:        request.GetSession().(*OAuthSession).UserID,
		Scopes:        db.NewJSON(scopesOf(request.GetGrantedScopes())),
		ExpiresAt:     expiresAt(ctx, fosite.RefreshToken),
	}

	return grant, client, model.Create(ctx, &grant)
}

func scopesOf(arguments fosite.Arguments) []string {
	return append([]string{}, arguments...)
}

// RevokeOAuthGrant disconnects an app: its tokens stop working and its refresh token can't make new ones.
func RevokeOAuthGrant(ctx context.Context, grant models.OAuthGrant) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := (oauthStore{}).RevokeRefreshToken(ctx, grant.RequestID); err != nil {
			return err
		}

		return (oauthStore{}).RevokeAccessToken(ctx, grant.RequestID)
	})
}

// PruneOAuth deletes expired codes and refresh tokens, ended connections, expired access tokens, and registered
// clients that never connected.
func PruneOAuth(ctx context.Context) error {
	now := date.Now(ctx)

	if _, err := model.Query[models.OAuthSecret]().WhereLt("expires_at", now).Delete(ctx); err != nil {
		return err
	}
	if _, err := model.Query[models.APIToken]().WhereEq("kind", models.OAuthToken).WhereLt("expires_at", now).Delete(ctx); err != nil {
		return err
	}

	expired, err := db.Table("oauth_grants").WhereLt("expires_at", now).Pluck[string](ctx, "request_id")
	if err != nil {
		return err
	}
	revoked, err := db.Table("oauth_grants").WhereNotNull("revoked_at").Pluck[string](ctx, "request_id")
	if err != nil {
		return err
	}
	ended := append(expired, revoked...)
	if len(ended) > 0 {
		if _, err := model.Query[models.OAuthSecret]().WhereIn("request_id", ended).Delete(ctx); err != nil {
			return err
		}
		if _, err := model.Query[models.OAuthGrant]().WhereIn("request_id", ended).Delete(ctx); err != nil {
			return err
		}
	}

	_, err = model.Query[models.OAuthClient]().
		WhereLt("created_at", now.AddDate(0, 0, -7)).
		WhereNotIn("id", db.Table("oauth_grants").Select("oauth_client_id")).
		WhereNotIn("id", db.Table("oauth_secrets").Select("oauth_client_id")).
		Delete(ctx)

	return err
}
