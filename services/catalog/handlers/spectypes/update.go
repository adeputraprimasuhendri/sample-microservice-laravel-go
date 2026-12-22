package spectypes

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type updateSpecType struct {
	Name     validation.Sometimes[string]  `json:"name"`
	DataType validation.Sometimes[string]  `json:"data_type"`
	Unit     validation.Sometimes[*string] `json:"unit"`
}

func (f *updateSpecType) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.DataType, rule.Required, rule.In("text", "number", "boolean")),
		rule.Field(&f.Unit, rule.Max(50)),
	)
}

func Update(r *web.Request) *web.Response {
	specType, err := model.FromRoute[models.SpecType](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateSpecType]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":      form.Name,
		"data_type": form.DataType,
		"unit":      form.Unit,
	}

	if err := model.Update(r, &specType, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "A spec type with this name already exists.")
		}
		return web.Fail(err)
	}

	return web.JSON(specType)
}
