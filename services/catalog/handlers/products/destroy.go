package products

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
