package productprices

import (
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Destroy(r *web.Request) *web.Response {
	price, err := loadPrice(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &price); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
