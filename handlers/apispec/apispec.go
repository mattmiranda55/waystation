package apispec

import (
	"io/fs"

	"go.laravel.com/web"

	"app/resources"
)

func Show(r *web.Request) *web.Response {
	spec, err := fs.ReadFile(resources.API, "openapi.json")
	if err != nil {
		return web.Fail(err)
	}

	return web.Text(string(spec)).WithHeader("Content-Type", "application/json")
}
