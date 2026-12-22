package productspecs

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// loadSpec finds the spec by {spec} path param and verifies it belongs
// to the {product} in the URL.
func loadSpec(r *web.Request) (models.ProductSpec, error) {
	productID, err := r.PathInt("product")
	if err != nil {
		return models.ProductSpec{}, err
	}

	specID, err := r.PathInt("spec")
	if err != nil {
		return models.ProductSpec{}, err
	}

	spec, err := model.Query[models.ProductSpec]().
		WhereEq("id", specID).
		WhereEq("product_id", productID).
		Sole(r)
	if err != nil {
		return models.ProductSpec{}, err
	}

	return spec, nil
}
