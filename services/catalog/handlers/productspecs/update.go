package productspecs

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type updateSpec struct {
	SpecTypeID validation.Sometimes[int64]  `json:"spec_type_id"`
	Value      validation.Sometimes[string] `json:"value"`
}

func (f *updateSpec) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SpecTypeID, rule.Required, model.Exists[models.SpecType]()),
		rule.Field(&f.Value, rule.Required, rule.Max(1000)),
	)
}

func Update(r *web.Request) *web.Response {
	spec, err := loadSpec(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateSpec]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"spec_type_id": form.SpecTypeID,
		"value":        form.Value,
	}

	if err := model.Update(r, &spec, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("spec_type_id", "This product already has a value for this spec type.")
		}
		return web.Fail(err)
	}

	return web.JSON(spec)
}
