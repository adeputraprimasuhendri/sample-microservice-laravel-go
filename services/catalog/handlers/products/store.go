package products

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storeProduct struct {
	MerchantID    int64   `json:"merchant_id"`
	CategoryID    int64   `json:"category_id"`
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	Description   *string `json:"description"`
	SKU           string  `json:"sku"`
	StockQuantity *int64  `json:"stock_quantity"`
	IsActive      *bool   `json:"is_active"`
}

func (f *storeProduct) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MerchantID, rule.Required),
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]()),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(10000)),
		rule.Field(&f.SKU, rule.Required, rule.Max(100)),
		rule.Field(&f.StockQuantity, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeProduct]()
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		MerchantID:  form.MerchantID,
		CategoryID:  form.CategoryID,
		Name:        form.Name,
		Slug:        form.Slug,
		Description: form.Description,
		SKU:         form.SKU,
	}
	if form.StockQuantity != nil {
		product.StockQuantity = *form.StockQuantity
	}
	if form.IsActive != nil {
		product.IsActive = *form.IsActive
	}

	if err := model.Create(r, &product); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("slug", "A product with this slug or SKU already exists.")
		}
		return web.Fail(err)
	}

	return web.JSON(product).WithStatus(201)
}
