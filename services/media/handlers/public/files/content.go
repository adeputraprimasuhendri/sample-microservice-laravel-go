package files

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func Content(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.MediaFile](r)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	obj, err := svc.GetObject(r, file.Path)
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment(file.OriginalName, obj.Body).
		WithHeader("Content-Type", file.MimeType).
		WithHeader("Cache-Control", "public, max-age=86400")
}
