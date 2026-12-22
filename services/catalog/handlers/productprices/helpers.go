package productprices

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// loadPrice finds the price by {price} path param and verifies it belongs
// to the {product} in the URL.
func loadPrice(r *web.Request) (models.ProductPrice, error) {
	productID, err := r.PathInt("product")
	if err != nil {
		return models.ProductPrice{}, err
	}

	priceID, err := r.PathInt("price")
	if err != nil {
		return models.ProductPrice{}, err
	}

	price, err := model.Query[models.ProductPrice]().
		WhereEq("id", priceID).
		WhereEq("product_id", productID).
		Sole(r)
	if err != nil {
		return models.ProductPrice{}, err
	}

	return price, nil
}
