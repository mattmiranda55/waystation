package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Company = factory.New(func(fake *factory.Faker) models.Company {
	return models.Company{
		Name:         fake.Company(),
		Domain:       new(fake.Unique().Slug() + ".example"),
		CustomFields: db.NewJSON(map[string]any{}),
	}
})

func OwnedBy(user models.User) func(*factory.Faker, *models.Company) {
	return func(_ *factory.Faker, company *models.Company) {
		company.OwnerID = &user.ID
	}
}

var CustomField = factory.New(func(fake *factory.Faker) models.CustomField {
	return models.CustomField{
		Entity: models.ContactField,
		Key:    fake.Unique().Word(),
		Label:  fake.Word(),
		Type:   models.TextField,
	}
})
