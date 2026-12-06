// Command apidocs writes the OpenAPI spec. Run it from the repository root with npm run api:docs.
package main

import (
	"context"
	"fmt"
	"os"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/support/apidocs"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	app, err := laravel.New(bootstrap.Options())
	if err != nil {
		return err
	}
	defer app.Close()

	spec, err := apidocs.Generate(context.Background(), ".", app.Routes())
	if err != nil {
		return err
	}

	return os.WriteFile(apidocs.SpecPath, spec, 0o644)
}
