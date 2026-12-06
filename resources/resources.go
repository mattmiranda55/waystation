package resources

import (
	"embed"
	"io/fs"
)

//go:embed views api/openapi.json
var files embed.FS

var Views, _ = fs.Sub(files, "views")

var API, _ = fs.Sub(files, "api")
