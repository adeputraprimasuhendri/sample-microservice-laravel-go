package spectypes

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	types, err := model.Query[models.SpecType]().
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(types)
}
