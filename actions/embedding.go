package actions

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

// MaxEmbedTokenLife is the longest a host app may make an embed token live, from iat to exp.
const MaxEmbedTokenLife = 10 * time.Minute

// EmbedRefusal is why an embedded view won't load. The message is written for the developer of the host app.
type EmbedRefusal struct {
	Message string
}

func (e *EmbedRefusal) Error() string {
	return e.Message
}

func refuse(message string) error {
	return &EmbedRefusal{Message: message}
}

var (
	ErrEmbedNoToken = refuse("This view needs an embed token. Reload the page to get a new one.")
	ErrEmbedTimeout = refuse("This view timed out. Reload the page to load it again.")
)

type EmbedAppForm struct {
	Name    string             `json:"name"`
	Origins []string           `json:"origins"`
	Access  models.EmbedAccess `json:"access"`
}

func (f *EmbedAppForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required.Message("Name the app that embeds Waystation."), rule.Max(100)),
		rule.Field(&f.Origins,
			rule.Required.Message("Add at least one origin."),
			rule.Max(20),
			rule.Each(
				rule.Regex(`(?i)^(https://[a-z0-9.-]+(:\d+)?|http://(localhost|127\.0\.0\.1)(:\d+)?)$`).
					Message("Use https:// origins with no path, such as https://app.example.com."),
				rule.Distinct,
			),
		),
		rule.Field(&f.Access, rule.Required, rule.In(models.EmbedAccesses...)),
	)
}

// NewEmbedSecret makes an app ID or signing secret with the given prefix.
func NewEmbedSecret(prefix string, size int) string {
	key := make([]byte, size)
	rand.Read(key)

	return prefix + hex.EncodeToString(key)
}

// AddEmbedApp saves a host app with a new secret and returns the secret, which is shown once.
func AddEmbedApp(ctx context.Context, form EmbedAppForm, user *models.User) (models.EmbedApp, string, error) {
	secret := NewEmbedSecret("wsemb_", 32)
	app := models.EmbedApp{
		Name:        form.Name,
		AppID:       NewEmbedSecret("emb_", 8),
		Secret:      crypt.NewEncrypted(secret),
		SecretHint:  secret[len(secret)-4:],
		Origins:     db.NewJSON(normalizeOrigins(form.Origins)),
		Access:      form.Access,
		CreatedByID: &user.ID,
	}
	if err := model.Create(ctx, &app); err != nil {
		return app, "", err
	}

	return app, secret, nil
}

// UpdateEmbedApp saves changes to a host app. Switching to read-only tokens ends its user sessions.
func UpdateEmbedApp(ctx context.Context, app *models.EmbedApp, form EmbedAppForm) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if form.Access == models.EmbedReadOnlyTokens {
			if _, err := db.Table("embed_sessions").WhereEq("embed_app_id", app.ID).WhereNotNull("user_id").Delete(ctx); err != nil {
				return err
			}
		}

		return model.Update(ctx, app, db.Values{"name": form.Name, "origins": db.NewJSON(normalizeOrigins(form.Origins)), "access": form.Access})
	})
}

// RotateEmbedSecret replaces a host app's secret and ends its open sessions, so views it embeds stop loading
// until its server signs with the new secret.
func RotateEmbedSecret(ctx context.Context, app *models.EmbedApp) (string, error) {
	secret := NewEmbedSecret("wsemb_", 32)
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("embed_sessions").WhereEq("embed_app_id", app.ID).Delete(ctx); err != nil {
			return err
		}

		return model.Update(ctx, app, db.Values{
			"secret": crypt.NewEncrypted(secret), "secret_hint": secret[len(secret)-4:], "secret_rotated_at": date.Now(ctx),
		})
	})

	return secret, err
}

func normalizeOrigins(origins []string) []string {
	normalized := make([]string, len(origins))
	for i, origin := range origins {
		normalized[i] = strings.ToLower(origin)
	}

	return normalized
}

// EmbedFrameAncestors is the Content-Security-Policy that lets only the host app's origins frame its views.
func EmbedFrameAncestors(app *models.EmbedApp) string {
	return "frame-ancestors " + strings.Join(app.Origins.V, " ")
}

type embedClaims struct {
	Issuer   string  `json:"iss"`
	Subject  *string `json:"sub"`
	IssuedAt *int64  `json:"iat"`
	Expires  *int64  `json:"exp"`
}

// StartEmbedSession checks a host app's signed token and opens a session for it. It returns the session ID the
// page sends back with each request. A token opens one session only.
func StartEmbedSession(ctx context.Context, token string) (models.EmbedSession, string, error) {
	var session models.EmbedSession
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return session, "", refuse("The embed token can't be read. Sign it as a JWT with HS256.")
	}
	var header struct {
		Alg string `json:"alg"`
	}
	var claims embedClaims
	if decodeSegment(parts[0], &header) != nil || decodeSegment(parts[1], &claims) != nil || header.Alg != "HS256" {
		return session, "", refuse("The embed token can't be read. Sign it as a JWT with HS256.")
	}

	app, err := model.Query[models.EmbedApp]().WhereEq("app_id", claims.Issuer).First(ctx)
	if db.IsNotFound(err) {
		return session, "", refuse("No host app has the app ID in the token's iss. Copy it from Settings, Embedding.")
	}
	if err != nil {
		return session, "", err
	}

	mac := hmac.New(sha256.New, []byte(app.Secret.Value))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		return session, "", refuse("The token's signature doesn't match. Sign it with " + app.Name + "'s current secret.")
	}

	now := date.Now(ctx)
	if claims.IssuedAt == nil || claims.Expires == nil {
		return session, "", refuse("The token needs iat and exp claims.")
	}
	issued, expires := time.Unix(*claims.IssuedAt, 0), time.Unix(*claims.Expires, 0)
	switch {
	case expires.Sub(issued) > MaxEmbedTokenLife:
		return session, "", refuse("The token lives longer than 10 minutes. Set exp at most 10 minutes after iat.")
	case !now.Before(expires):
		return session, "", refuse("The embed token expired. Reload the page to get a new one.")
	case issued.After(now.Add(time.Minute)):
		return session, "", refuse("The token's iat is in the future. Check the clock on the server that signs tokens.")
	}

	if claims.Subject != nil {
		if app.Access == models.EmbedReadOnlyTokens {
			return session, "", refuse(app.Name + " only takes read-only tokens. Leave sub empty.")
		}
		user, err := model.Query[models.User]().WhereEq("status", models.Active).WhereEq("email", strings.ToLower(*claims.Subject)).First(ctx)
		if db.IsNotFound(err) {
			return session, "", refuse("No active Waystation user has the email in the token's sub.")
		}
		if err != nil {
			return session, "", err
		}
		session.UserID = &user.ID
		session.User = &user
	}

	id := NewEmbedSecret("", 32)
	session.EmbedAppID = app.ID
	session.App = &app
	session.TokenHash = models.HashToken(token)
	session.SessionHash = models.HashToken(id)
	session.ExpiresAt = now.Add(config.From(ctx).Session.Lifetime)
	session.CreatedAt = now

	used, err := db.Table("embed_sessions").WhereEq("token_hash", session.TokenHash).Exists(ctx)
	if err != nil {
		return session, "", err
	}
	if used {
		return session, "", refuse("This embed token was already used. Sign a new token for each page load.")
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &session); err != nil {
			return err
		}

		return model.Update(ctx, &app, db.Values{"last_used_at": now})
	})

	return session, id, err
}

// ResumeEmbedSession finds the open session for an ID and keeps it open for another session lifetime.
func ResumeEmbedSession(ctx context.Context, id string) (models.EmbedSession, error) {
	now := date.Now(ctx)
	session, err := model.Query[models.EmbedSession]().
		With("app", "user").
		WhereEq("session_hash", models.HashToken(id)).
		Where("expires_at", ">", now).
		First(ctx)
	if db.IsNotFound(err) {
		return session, ErrEmbedTimeout
	}
	if err != nil {
		return session, err
	}
	if session.UserID != nil && (session.User == nil || session.User.Status != models.Active) {
		return session, ErrEmbedTimeout
	}

	return session, model.Update(ctx, &session, db.Values{"expires_at": now.Add(config.From(ctx).Session.Lifetime)})
}

// PruneEmbedSessions deletes sessions that timed out.
func PruneEmbedSessions(ctx context.Context) error {
	_, err := db.Table("embed_sessions").Where("expires_at", "<=", date.Now(ctx)).Delete(ctx)

	return err
}

func decodeSegment(segment string, into any) error {
	raw, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		return err
	}

	return json.Unmarshal(raw, into)
}
