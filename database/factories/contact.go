package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Contact = factory.New(func(fake *factory.Faker) models.Contact {
	email := fake.Unique().Email()

	return models.Contact{
		Email:           email,
		NormalizedEmail: models.NormalizeEmail(email),
		Name:            new(fake.Name()),
		LifecycleStage:  models.Subscriber,
		CustomFields:    db.NewJSON(map[string]any{}),
	}
})

func ContactOwnedBy(user models.User) func(*factory.Faker, *models.Contact) {
	return func(_ *factory.Faker, contact *models.Contact) {
		contact.OwnerID = &user.ID
	}
}

func AtCompany(company models.Company) func(*factory.Faker, *models.Contact) {
	return func(_ *factory.Faker, contact *models.Contact) {
		contact.CompanyID = &company.ID
	}
}

var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	return models.Tag{Name: fake.Unique().Word()}
})
