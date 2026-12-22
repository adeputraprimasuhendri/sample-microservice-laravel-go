package productspecs

import (
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Destroy(r *web.Request) *web.Response {
	spec, err := loadSpec(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &spec); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
