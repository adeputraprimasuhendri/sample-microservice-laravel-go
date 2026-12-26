package mediafiles

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Destroy(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.MediaFile](r)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	if err := svc.Delete(r, file.Path); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &file); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
