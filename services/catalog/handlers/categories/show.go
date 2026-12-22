package categories

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	cat, err := model.Query[models.Category]().
		With("children").
		FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(cat)
}
