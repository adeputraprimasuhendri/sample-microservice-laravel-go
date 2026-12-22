package productprices

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type updatePrice struct {
	PriceType validation.Sometimes[string]          `json:"price_type"`
	Amount    validation.Sometimes[numeric.Decimal] `json:"amount"`
	Currency  validation.Sometimes[string]          `json:"currency"`
}

func (f *updatePrice) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PriceType, rule.Required, rule.Max(50)),
		rule.Field(&f.Amount, rule.Required, rule.Min(0)),
		rule.Field(&f.Currency, rule.Max(3)),
	)
}

func Update(r *web.Request) *web.Response {
	price, err := loadPrice(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updatePrice]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"price_type": form.PriceType,
		"amount":     form.Amount,
		"currency":   form.Currency,
	}

	if err := model.Update(r, &price, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("price_type", "This product already has a price for this type.")
		}
		return web.Fail(err)
	}

	return web.JSON(price)
}
