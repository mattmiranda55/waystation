package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            models.Member,
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func Admin(_ *factory.Faker, user *models.User) {
	user.Role = models.Admin
}

func Manager(_ *factory.Faker, user *models.User) {
	user.Role = models.Manager
}

func Deactivated(_ *factory.Faker, user *models.User) {
	user.Status = models.Deactivated
}

func Marketing(_ *factory.Faker, user *models.User) {
	user.Role = models.Marketing
}
