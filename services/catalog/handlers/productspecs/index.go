package productspecs

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	productID, err := r.PathInt("product")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Find[models.Product](r, productID); err != nil {
		return web.Fail(err)
	}

	specs, err := model.Query[models.ProductSpec]().
		With("spec_type").
		WhereEq("product_id", productID).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(specs)
}
