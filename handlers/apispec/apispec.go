package apispec

import (
	"io/fs"
	"net/http"
	"path"

	"go.laravel.com/web"

	"app/resources"
)

func Show(r *web.Request) *web.Response {
	return serve("openapi.json")
}

func Docs(r *web.Request) *web.Response {
	return serve(path.Join("docs", r.PathValue("file")))
}

func serve(name string) *web.Response {
	contents, err := fs.ReadFile(resources.API, name)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.Text(string(contents)).WithHeader("Content-Type", contentType(name))
}

func contentType(name string) string {
	switch path.Ext(name) {
	case ".json":
		return "application/json"
	case ".md":
		return "text/markdown; charset=utf-8"
	default:
		return "text/plain; charset=utf-8"
	}
}
