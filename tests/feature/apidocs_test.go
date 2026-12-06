package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/support/apidocs"
	"app/tests"
)

func TestTheOpenAPISpecIsUpToDate(t *testing.T) {
	root := filepath.Join("..", "..")

	app, err := laravel.New(bootstrap.Options())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()

	want, err := apidocs.Generate(t.Context(), root, app.Routes())
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(root, apidocs.SpecPath))
	if err != nil {
		t.Fatal(err)
	}

	if string(got) != string(want) {
		t.Errorf("%s is out of date. Run npm run api:docs and commit the result.", apidocs.SpecPath)
	}
}

func TestTheOpenAPISpecIsServed(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/openapi.json").
		AssertOK().
		AssertHeader("Content-Type", "application/json").
		AssertJSONPath("info.title", "Waystation API")
}
