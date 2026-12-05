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

func fixtureName(page string) string {
	return strings.ToLower(strings.NewReplacer("/", "-", ":", "-").Replace(page)) + ".json"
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
