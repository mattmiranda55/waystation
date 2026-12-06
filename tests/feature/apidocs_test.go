package feature_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/support/apidocs"
	"app/tests"
)

func TestTheAPIDocsAreUpToDate(t *testing.T) {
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

	dir := filepath.Join(root, apidocs.Dir)
	got := map[string][]byte{}
	err = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		name, _ := filepath.Rel(dir, path)
		got[filepath.ToSlash(name)], err = os.ReadFile(path)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	for name, contents := range want {
		if string(got[name]) != string(contents) {
			t.Errorf("%s/%s is out of date. Run npm run api:docs and commit the result.", apidocs.Dir, name)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("%s/%s is no longer generated. Run npm run api:docs and commit the result.", apidocs.Dir, name)
		}
	}
}

func TestTheOpenAPISpecIsServed(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/openapi.json").
		AssertOK().
		AssertHeader("Content-Type", "application/json").
		AssertJSONPath("info.title", "Waystation API")
}

func TestTheMarkdownDocsAreServed(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/v1/docs/llms.txt").
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertSee("Waystation API")

	client.Get("/api/v1/docs/contacts.md").
		AssertOK().
		AssertHeader("Content-Type", "text/markdown; charset=utf-8")

	client.Get("/api/v1/docs/missing.md").AssertNotFound()
}
