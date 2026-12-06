package apidocs

import (
	"context"
	"fmt"
	"os"

	"github.com/mattmiranda55/openapi-go/laravel"
	"github.com/mattmiranda55/openapi-go/openapi"
	"go.laravel.com/web"
)

const SpecPath = "resources/api/openapi.json"

// Generate builds the OpenAPI spec from the source in dir. It loads packages with the Go toolchain, so it only runs in development and tests.
func Generate(ctx context.Context, dir string, routes []web.Route) ([]byte, error) {
	doc, err := laravel.Generate(ctx, laravel.Config{
		Dir:     dir,
		Routes:  routes,
		Include: []string{"/api/v1/*"},
		Exclude: []string{"/api/v1/openapi.json"},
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

	return doc.JSON()
}
