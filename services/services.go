package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	App *laravel.App

	// PasswordSignIn lives in .env so an admin account can't turn off the only way back in.
	PasswordSignIn bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		App:            app,
		PasswordSignIn: env.Bool("PASSWORD_SIGN_IN", true),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
