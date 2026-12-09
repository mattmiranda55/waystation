package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Settings = factory.New(func(fake *factory.Faker) models.Settings {
	return models.Settings{
		OrganizationName:       fake.Company(),
		Timezone:               "America/New_York",
		AutoAssociateCompanies: true,
		TrackOpens:             true,
		TrackClicks:            true,
	}
})
