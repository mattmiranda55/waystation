package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var APIToken = factory.New(func(fake *factory.Faker) models.APIToken {
	return models.APIToken{
		Kind:      models.PersonalToken,
		Name:      fake.Sentence(),
		TokenHash: models.HashToken(models.NewTokenSecret()),
	}
}).For("user", User)

func Secret(secret string) func(*factory.Faker, *models.APIToken) {
	return func(_ *factory.Faker, token *models.APIToken) {
		token.TokenHash = models.HashToken(secret)
	}
}

func Scoped(scopes ...string) func(*factory.Faker, *models.APIToken) {
	return func(_ *factory.Faker, token *models.APIToken) {
		token.Scopes = new(db.NewJSON(scopes))
	}
}
