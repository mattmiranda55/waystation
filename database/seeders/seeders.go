package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

// Development users. Each one signs in with the password "password" and calls the API with its token.
var devUsers = []struct {
	name  string
	email string
	role  models.Role
	token string
}{
	{"Admin User", "admin@example.com", models.Admin, "wst_dev_admin_token_do_not_use_in_production"},
	{"Manager User", "manager@example.com", models.Manager, "wst_dev_manager_token_do_not_use_in_production"},
	{"Member User", "member@example.com", models.Member, "wst_dev_member_token_do_not_use_in_production"},
}

func database(ctx context.Context) error {
	if _, err := factories.Settings.Create(ctx, func(settings *models.Settings) {
		settings.OrganizationName = "Northwind Traders"
	}); err != nil {
		return err
	}

	users := []models.User{}
	for _, dev := range devUsers {
		user, err := factories.User.Create(ctx, func(user *models.User) {
			user.Name = dev.name
			user.Email = dev.email
			user.Role = dev.role
			if len(users) > 0 {
				user.ManagerID = &users[len(users)-1].ID
			}
			if dev.role == models.Manager {
				user.Team = new("Sales")
			}
		})
		if err != nil {
			return err
		}

		_, err = factories.APIToken.For("user", user).Create(ctx, func(token *models.APIToken) {
			token.Name = "Development"
			token.TokenHash = models.HashToken(dev.token)
		})
		if err != nil {
			return err
		}
		users = append(users, user)
	}

	return crm(ctx, users)
}
