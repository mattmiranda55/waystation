package sessions

import (
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/microsoft"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	settings, err := models.CurrentSettings(r)
	if err != nil {
		return web.Fail(err)
	}
	if settings == nil {
		return web.RedirectRoute("setup")
	}

	return inertia.Render("Auth/Login", inertia.Props{
		"organization":     settings.OrganizationName,
		"microsoftEnabled": microsoft.Enabled(r),
		"passwordEnabled":  services.From(r).PasswordSignIn,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	if !services.From(r).PasswordSignIn {
		return web.Invalid("email", "Password sign-in is turned off. Sign in with Microsoft.")
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many sign-in attempts. Wait a minute and try again."))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)

		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	return auth.RedirectIntended("/contacts")
}

type Logout struct {
	AllDevices bool `json:"all_devices"`
}

// Destroy signs out. With all_devices it also ends the user's sessions in every other browser.
func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[Logout]()
	if err != nil {
		return web.Fail(err)
	}

	if form.AllDevices {
		r.Session().DestroyOtherSessions(strconv.FormatInt(models.CurrentUser(r).ID, 10))
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}
