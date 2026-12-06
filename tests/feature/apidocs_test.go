package feature_test

import (
	"path/filepath"
	"testing"

	"github.com/mattmiranda55/openapi-go/project"

	"app/tests"
)

func TestTheAPIDocsAreUpToDate(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	cfg, err := project.Load(filepath.Join(root, project.ConfigFile))
	if err != nil {
		t.Fatal(err)
	}

	files, err := project.Generate(t.Context(), root, cfg, func(message string) { t.Log(message) })
	if err != nil {
		t.Fatal(err)
	}

	stale, err := project.Diff(root, cfg, files)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range stale {
		t.Errorf("%s is out of date. Run npm run api:docs and commit the result.", file)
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
