package merchantprofiles

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	profile, err := model.FromRoute[models.MerchantProfile](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &profile); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
