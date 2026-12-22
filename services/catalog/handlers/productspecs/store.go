package productspecs

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storeSpec struct {
	SpecTypeID int64  `json:"spec_type_id"`
	Value      string `json:"value"`
}

func (f *storeSpec) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SpecTypeID, rule.Required, model.Exists[models.SpecType]()),
		rule.Field(&f.Value, rule.Required, rule.Max(1000)),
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

	form, err := r.Validate[storeSpec]()
	if err != nil {
		return web.Fail(err)
	}

	spec := models.ProductSpec{
		ProductID:  productID,
		SpecTypeID: form.SpecTypeID,
		Value:      form.Value,
	}

	if err := model.Create(r, &spec); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("spec_type_id", "This product already has a value for this spec type.")
		}
		return web.Fail(err)
	}

	return web.JSON(spec).WithStatus(201)
}
