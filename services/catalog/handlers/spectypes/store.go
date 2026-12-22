package spectypes

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storeSpecType struct {
	Name     string  `json:"name"`
	DataType string  `json:"data_type"`
	Unit     *string `json:"unit"`
}

func (f *storeSpecType) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.DataType, rule.Required, rule.In("text", "number", "boolean")),
		rule.Field(&f.Unit, rule.Max(50)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeSpecType]()
	if err != nil {
		return web.Fail(err)
	}

	specType := models.SpecType{
		Name:     form.Name,
		DataType: form.DataType,
		Unit:     form.Unit,
	}

	if err := model.Create(r, &specType); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "A spec type with this name already exists.")
		}
		return web.Fail(err)
	}

	return web.JSON(specType).WithStatus(201)
}
