package merchantprofiles

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreMerchantProfile struct {
	StoreName   string  `json:"store_name"`
	Description *string `json:"description"`
	Phone       *string `json:"phone"`
	Address     *string `json:"address"`
	City        *string `json:"city"`
	Province    *string `json:"province"`
	PostalCode  *string `json:"postal_code"`
}

func (f *StoreMerchantProfile) Rules() validation.Rules {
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

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreMerchantProfile]()
	if err != nil {
		return web.Fail(err)
	}

	profile := models.MerchantProfile{
		StoreName:   form.StoreName,
		Description: form.Description,
		Phone:       form.Phone,
		Address:     form.Address,
		City:        form.City,
		Province:    form.Province,
		PostalCode:  form.PostalCode,
	}

	if err := model.Create(r, &profile); err != nil {
		return web.Fail(err)
	}

	return web.Created(profile)
}
