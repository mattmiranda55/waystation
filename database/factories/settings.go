package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Settings = factory.New(func(fake *factory.Faker) models.Settings {
	return models.Settings{
		OrganizationName:       fake.Company(),
		Timezone:               "America/New_York",
		PasswordSignIn:         true,
		AutoAssociateCompanies: true,
		TrackOpens:             true,
		TrackClicks:            true,
	}
})

func PasswordSignInOff(_ *factory.Faker, settings *models.Settings) {
	settings.PasswordSignIn = false
}
