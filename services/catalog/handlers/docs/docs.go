package docs

import (
	_ "embed"

	"go.laravel.com/web"
)

//go:embed openapi.yaml
var spec string

//go:embed swagger.html
var swaggerHTML string

func Spec(*web.Request) *web.Response {
	return web.Text(spec).WithHeader("Content-Type", "application/yaml")
}

func UI(*web.Request) *web.Response {
	return web.HTML(swaggerHTML)
}
