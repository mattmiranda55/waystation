package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var List = factory.New(func(fake *factory.Faker) models.List {
	return models.List{Name: fake.Sentence(), Kind: models.StaticList}
}).For("owner", User)
