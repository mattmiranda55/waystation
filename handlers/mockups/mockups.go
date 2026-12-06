package mockups

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/web"
)

//go:embed fixtures
var fixtures embed.FS

// Page renders a design mockup with fake props from fixtures/shared.json plus the page's own fixture file.
// A page written as "Component:variant" renders Component with the variant's fixture, for states like an expired link.
func Page(page string) web.Handler {
	component, _, _ := strings.Cut(page, ":")

	return func(r *web.Request) *web.Response {
		props := inertia.Props{}

		for _, name := range []string{"shared.json", fixtureName(page)} {
			if err := load(name, props); err != nil {
				return web.Fail(err)
			}
		}

		return inertia.Render(component, props)
	}
}

// Mail previews an email view from resources/views/mails with fake data from fixtures/mail-<name>.json.
func Mail(name string) web.Handler {
	return func(r *web.Request) *web.Response {
		data := map[string]any{}
		if err := load("mail-"+name+".json", data); err != nil {
			return web.Fail(err)
		}

		return preview(r, mail.Message{View: "mails." + name, Data: data})
	}
}

// ResetPasswordMail previews the framework's reset email, which renders the published view in resources/views/vendor/auth.
func ResetPasswordMail(r *web.Request) *web.Response {
	return preview(r, auth.ResetPasswordEmail{URL: "http://localhost:8000/reset-password/1"})
}

func preview(r *web.Request, mailable mail.Mailable) *web.Response {
	email, err := mail.Render(r, mailable)
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML(email.HTML)
}

func fixtureName(page string) string {
	return strings.ToLower(strings.NewReplacer("/", "-", ":", "-").Replace(page)) + ".json"
}

func load(name string, props map[string]any) error {
	data, err := fixtures.ReadFile("fixtures/" + name)
	if err != nil {
		return fmt.Errorf("read mockup fixture %s: %w", name, err)
	}

	if err := json.Unmarshal(data, &props); err != nil {
		return fmt.Errorf("decode mockup fixture %s: %w", name, err)
	}

	return nil
}
