package products

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	product, err := model.Query[models.Product]().
		With("category", "prices", "specs", "specs.spec_type").
		WhereEq("is_active", true).
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(product)
}
