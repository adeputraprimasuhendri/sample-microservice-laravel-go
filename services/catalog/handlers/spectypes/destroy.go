package spectypes

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	specType, err := model.FromRoute[models.SpecType](r)
	if err != nil {
		return web.Fail(err)
	}

	// Refuse if any products use this spec type (FK is RESTRICT).
	inUse, err := model.Query[models.ProductSpec]().
		WhereEq("spec_type_id", specType.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if inUse {
		return web.Invalid("id", "Cannot delete a spec type that is in use by products.")
	}

	if err := model.Delete(r, &specType); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
