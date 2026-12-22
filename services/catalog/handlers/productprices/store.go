package productprices

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storePrice struct {
	PriceType string          `json:"price_type"`
	Amount    numeric.Decimal `json:"amount"`
	Currency  *string         `json:"currency"`
}

func (f *storePrice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PriceType, rule.Required, rule.Max(50)),
		rule.Field(&f.Amount, rule.Required, rule.Min(0)),
		rule.Field(&f.Currency, rule.Max(3)),
	)
}

func Store(r *web.Request) *web.Response {
	productID, err := r.PathInt("product")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Find[models.Product](r, productID); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[storePrice]()
	if err != nil {
		return web.Fail(err)
	}

	price := models.ProductPrice{
		ProductID: productID,
		PriceType: form.PriceType,
		Amount:    form.Amount,
	}
	if form.Currency != nil {
		price.Currency = *form.Currency
	}

	if err := model.Create(r, &price); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("price_type", "This product already has a price for this type.")
		}
		return web.Fail(err)
	}

	return web.JSON(price).WithStatus(201)
}
