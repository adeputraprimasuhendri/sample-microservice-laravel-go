package mediafiles

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.MediaFile](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(file)
}
