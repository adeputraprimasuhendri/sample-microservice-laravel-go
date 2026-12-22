package products

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type updateProduct struct {
	MerchantID    validation.Sometimes[int64]   `json:"merchant_id"`
	CategoryID    validation.Sometimes[int64]   `json:"category_id"`
	Name          validation.Sometimes[string]  `json:"name"`
	Slug          validation.Sometimes[string]  `json:"slug"`
	Description   validation.Sometimes[*string] `json:"description"`
	SKU           validation.Sometimes[string]  `json:"sku"`
	StockQuantity validation.Sometimes[int64]   `json:"stock_quantity"`
	IsActive      validation.Sometimes[bool]    `json:"is_active"`
}

func (f *updateProduct) Rules() validation.Rules {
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

func Update(r *web.Request) *web.Response {
	product, err := model.FromRoute[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateProduct]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"merchant_id":    form.MerchantID,
		"category_id":    form.CategoryID,
		"name":           form.Name,
		"slug":           form.Slug,
		"description":    form.Description,
		"sku":            form.SKU,
		"stock_quantity": form.StockQuantity,
		"is_active":      form.IsActive,
	}

	if err := model.Update(r, &product, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("slug", "A product with this slug or SKU already exists.")
		}
		return web.Fail(err)
	}

	return web.JSON(product)
}
