package me

import (
	"go.laravel.com/web"

	"app/middleware"
	"app/models"
	"app/support/api"
)

type Me struct {
	models.User
	Token models.APIToken `json:"token"`
}

func Show(r *web.Request) *web.Response {
	token := *middleware.Token(r)
	token.User = nil

	return api.Item(Me{User: *models.CurrentUser(r), Token: token})
}
