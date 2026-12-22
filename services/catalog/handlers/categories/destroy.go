package categories

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	cat, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	// Only allow deleting leaf categories (no children).
	hasChildren, err := model.Query[models.Category]().
		WhereEq("parent_id", cat.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if hasChildren {
		return web.Invalid("id", "Cannot delete a category that has children. Remove or move child categories first.")
	}

	if err := model.Delete(r, &cat); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
