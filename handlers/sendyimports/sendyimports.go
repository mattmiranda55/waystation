// Package sendyimports starts imports from a Sendy install's database.
package sendyimports

import (
	"errors"
	"fmt"

	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SendyForm struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Database string `json:"database"`
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *SendyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Host, rule.Message(rule.Required, "Enter the database host."), rule.Max(255)),
		rule.Field(&f.Port, rule.Message(rule.Required, "Enter the port."), rule.Message(rule.Between(1, 65535), "Enter a port from 1 to 65535.")),
		rule.Field(&f.Database, rule.Message(rule.Required, "Enter the database name."), rule.Max(64)),
		rule.Field(&f.Username, rule.Message(rule.Required, "Enter a username."), rule.Max(255)),
		rule.Field(&f.Password, rule.Message(rule.Required, "Enter the password."), rule.Max(500)),
	)
}

func (f *SendyForm) Connection() actions.SendyDatabase {
	return actions.SendyDatabase{Host: f.Host, Port: f.Port, Database: f.Database, Username: f.Username, Password: f.Password}
}

// Check connects to the database, and turns a failure into an error on the host field.
func Check(r *web.Request, form *SendyForm) (actions.SendyCounts, *web.Response) {
	counts, err := actions.CheckSendy(r, form.Connection())
	if problem, ok := errors.AsType[*actions.ImportProblem](err); ok {
		return counts, web.Fail(actions.Invalid("host", problem.Message))
	}
	if err != nil {
		return counts, web.Fail(actions.Invalid("host", fmt.Sprintf("Waystation couldn't reach %s. %s", form.Host, err)))
	}

	return counts, nil
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SendyForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, failed := Check(r, &form); failed != nil {
		return failed
	}

	user := models.CurrentUser(r)
	imp := models.Import{
		Source:      models.SendyImport,
		Name:        fmt.Sprintf("Sendy database %s on %s", form.Database, form.Host),
		UserID:      &user.ID,
		Credentials: new(crypt.NewEncrypted(form.Password)),
	}
	imp.Options.V = models.ImportOptions{
		UpdateExisting: true,
		Host:           form.Host,
		Port:           form.Port,
		Database:       form.Database,
		Username:       form.Username,
	}
	if err := actions.StartImport(r, &imp); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", map[string]string{"title": "Sendy import started", "color": "success"})

	return web.Back()
}
