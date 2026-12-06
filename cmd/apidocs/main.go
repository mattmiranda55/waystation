// Command apidocs writes the OpenAPI spec and Markdown docs. Run it from the repository root with npm run api:docs.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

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

	files, err := apidocs.Generate(context.Background(), ".", app.Routes())
	if err != nil {
		return err
	}

	if err := os.RemoveAll(filepath.Join(apidocs.Dir, "docs")); err != nil {
		return err
	}

	for name, contents := range files {
		path := filepath.Join(apidocs.Dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, contents, 0o644); err != nil {
			return err
		}
	}

	return nil
}
