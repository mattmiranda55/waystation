package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var List = factory.New(func(fake *factory.Faker) models.List {
	return models.List{Name: fake.Sentence(), Kind: models.StaticList}
}).For("owner", User)

var Template = factory.New(func(fake *factory.Faker) models.Template {
	return models.Template{
		Name:    fake.Sentence(),
		Subject: fake.Sentence(),
		HTML:    "<p>Hi {{contact.first_name}}</p><a href=\"{{unsubscribe_url}}\">Unsubscribe</a>",
		Text:    "Hi {{contact.first_name}}\n\nUnsubscribe: {{unsubscribe_url}}",
	}
})
