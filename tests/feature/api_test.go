package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAPIRequiresAToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/me").AssertUnauthorized()
	client.WithToken("wst_not_a_real_token").GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestATokenShowsItsUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user, "contacts:read")

	client.WithToken(token).GetJSON("/api/v1/me").
		AssertOK().
		AssertJSONPath("data.id", user.ID).
		AssertJSONPath("data.email", user.Email).
		AssertJSONPath("data.token.scopes", []string{"contacts:read"}).
		AssertJSONMissingPath("data.token.user")
}

func TestRevokedTokensAreRejected(t *testing.T) {
	client := tests.New(t)
	secret := models.NewTokenSecret()
	client.Create(factories.APIToken.State(factories.Secret(secret), func(fake *factory.Faker, token *models.APIToken) {
		token.RevokedAt = new(fake.Past(time.Hour))
	}))

	client.WithToken(secret).GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestExpiredTokensAreRejected(t *testing.T) {
	client := tests.New(t)
	secret := models.NewTokenSecret()
	client.Create(factories.APIToken.State(factories.Secret(secret), func(fake *factory.Faker, token *models.APIToken) {
		token.ExpiresAt = new(fake.Past(time.Hour))
	}))

	client.WithToken(secret).GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestDeactivatedUsersCantUseTheirTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Deactivated))
	token := tests.Token(client, user)

	client.WithToken(token).GetJSON("/api/v1/me").AssertUnauthorized()
}

func TestUsingATokenRecordsWhenItWasLastUsed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.Token(client, user)

	client.WithToken(token).GetJSON("/api/v1/me").AssertOK()

	stored, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.LastUsedAt == nil {
		t.Error("expected last_used_at to be set")
	}
}
