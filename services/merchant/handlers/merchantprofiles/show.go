package merchantprofiles

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	profile, err := model.FromRoute[models.MerchantProfile](r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(profile)
}
