package tests

import (
	"encoding/json"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return NewApp(t, bootstrap.Options(), with...)
}

// NewApp is New for a test that changes the application's options.
func NewApp(t testing.TB, options laravel.Options, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, options, with...)
}

func NextCursor(t testing.TB, res *webtest.Response) string {
	var page struct {
		NextCursor string `json:"next_cursor"`
	}
	if err := json.Unmarshal([]byte(res.Body), &page); err != nil {
		t.Fatal(err)
	}

	return page.NextCursor
}

// Token creates an API token for user and returns its secret. With no scopes, the token has every scope.
func Token(client *laraveltest.Client, user models.User, scopes ...string) string {
	secret := models.NewTokenSecret()

	token := factories.APIToken.For("user", user).State(factories.Secret(secret))
	if len(scopes) > 0 {
		token = token.State(factories.Scoped(scopes...))
	}
	client.Create(token)

	return secret
}
