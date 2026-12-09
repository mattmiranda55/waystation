// Package userpasswordresets lets an admin email a user a password reset link.
package userpasswordresets

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r, "user")
	if err != nil {
		return web.Fail(err)
	}
	if user.Status != models.Active || user.Password == "" {
		return web.Abortf(http.StatusConflict, "%s doesn't sign in with a password.", user.Name)
	}

	if err := auth.SendResetLink[models.User](r, user.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Password reset email sent", "color": "success"})

	return web.Back()
}
