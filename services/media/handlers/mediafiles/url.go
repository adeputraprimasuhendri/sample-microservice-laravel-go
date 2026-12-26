package mediafiles

import (
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

func URL(r *web.Request) *web.Response {
	file, err := model.FromRoute[models.MediaFile](r)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	url, err := svc.PresignedURL(r, file.Path, 15*time.Minute)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{
		"url":        url,
		"expires_in": "900",
	})
}
