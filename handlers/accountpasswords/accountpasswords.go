// Package accountpasswords changes the signed-in user's password.
package accountpasswords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Change struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(12), hash.Password, rule.Confirmed),
	)
}

// Update changes the password and signs out every other device.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Password changed", "color": "success"})

	return web.Back()
}
