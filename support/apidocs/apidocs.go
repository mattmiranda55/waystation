package apidocs

import (
	"context"
	"fmt"
	"os"

	"github.com/mattmiranda55/openapi-go/laravel"
	"github.com/mattmiranda55/openapi-go/markdown"
	"github.com/mattmiranda55/openapi-go/openapi"
	"go.laravel.com/web"
)

// Dir holds the generated docs, relative to the repository root.
const Dir = "resources/api"

// Generate builds the OpenAPI spec and the Markdown docs from the source in root, keyed by path under Dir. It loads packages with the Go toolchain, so it only runs in development and tests.
func Generate(ctx context.Context, root string, routes []web.Route) (map[string][]byte, error) {
	doc, err := laravel.Generate(ctx, laravel.Config{
		Dir:     root,
		Routes:  routes,
		Include: []string{"/api/v1/*"},
		Exclude: []string{"/api/v1/openapi.json", "/api/v1/docs/*", "/api/v1/mcp"},
		Info:    openapi.Info{Title: "Waystation API", Version: "1.0.0"},
		Servers: []openapi.Server{{URL: "http://localhost:8000", Description: "Local development"}},
		SecuritySchemes: map[string]*openapi.SecurityScheme{
			"bearer": {Type: "http", Scheme: "bearer", BearerFormat: "wst_ token"},
		},
		Middleware: map[string]laravel.Middleware{
			"app/middleware.Authenticate":        {Responses: []int{401}, Security: "bearer"},
			"app/middleware.RequireScope":        {Responses: []int{403}, Security: "bearer", Scopes: true},
			"go.laravel.com/middleware.Throttle": {Responses: []int{429}},
		},
		Responses: []laravel.ResponseHelper{
			{Func: "app/support/api.Item", Status: 200, Wrap: "data"},
			{Func: "app/support/api.Created", Status: 201, Wrap: "data"},
			{Func: "app/support/api.List", Status: 200},
		},
		Warn: func(message string) {
			fmt.Fprintln(os.Stderr, "warning:", message)
		},
	})
	if err != nil {
		return nil, fmt.Errorf("generating the OpenAPI spec: %w", err)
	}

	spec, err := doc.JSON()
	if err != nil {
		return nil, err
	}

	// Links stay relative because each install serves the docs from its own host.
	pages, err := markdown.Render(doc, markdown.Options{Spec: "../openapi.json"})
	if err != nil {
		return nil, fmt.Errorf("rendering the Markdown docs: %w", err)
	}

	files := map[string][]byte{"openapi.json": spec}
	for name, page := range pages {
		files["docs/"+name] = page
	}

	return files, nil
}
