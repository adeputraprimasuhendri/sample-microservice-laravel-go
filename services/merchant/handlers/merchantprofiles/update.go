package merchantprofiles

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type updateMerchantProfile struct {
	StoreName   validation.Sometimes[string]  `json:"store_name"`
	Description validation.Sometimes[*string] `json:"description"`
	Phone       validation.Sometimes[*string] `json:"phone"`
	Address     validation.Sometimes[*string] `json:"address"`
	City        validation.Sometimes[*string] `json:"city"`
	Province    validation.Sometimes[*string] `json:"province"`
	PostalCode  validation.Sometimes[*string] `json:"postal_code"`
}

func (f *updateMerchantProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StoreName, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.Phone, rule.Max(20)),
		rule.Field(&f.Address, rule.Max(500)),
		rule.Field(&f.City, rule.Max(100)),
		rule.Field(&f.Province, rule.Max(100)),
		rule.Field(&f.PostalCode, rule.Max(10)),
	)
}

func Update(r *web.Request) *web.Response {
	profile, err := model.FromRoute[models.MerchantProfile](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateMerchantProfile]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"store_name":  form.StoreName,
		"description": form.Description,
		"phone":       form.Phone,
		"address":     form.Address,
		"city":        form.City,
		"province":    form.Province,
		"postal_code": form.PostalCode,
	}

	if err := model.Update(r, &profile, values); err != nil {
		return web.Fail(err)
	}

	return web.JSON(profile)
}
