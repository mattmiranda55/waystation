package mockups

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

//go:embed fixtures
var fixtures embed.FS

// Page renders a design mockup with fake props from fixtures/shared.json plus the page's own fixture file.
func Page(component string) web.Handler {
	return func(r *web.Request) *web.Response {
		props := inertia.Props{}

		for _, name := range []string{"shared.json", fixtureName(component)} {
			if err := load(name, props); err != nil {
				return web.Fail(err)
			}
		}

		return inertia.Render(component, props)
	}
}

func fixtureName(component string) string {
	return strings.ToLower(strings.ReplaceAll(component, "/", "-")) + ".json"
}

func load(name string, props inertia.Props) error {
	data, err := fixtures.ReadFile("fixtures/" + name)
	if err != nil {
		return fmt.Errorf("read mockup fixture %s: %w", name, err)
	}

	if err := json.Unmarshal(data, &props); err != nil {
		return fmt.Errorf("decode mockup fixture %s: %w", name, err)
	}

	return nil
}
