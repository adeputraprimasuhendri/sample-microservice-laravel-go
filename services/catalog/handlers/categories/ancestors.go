package categories

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Ancestors(r *web.Request) *web.Response {
	id, err := r.PathInt("category")
	if err != nil {
		return web.Fail(err)
	}

	// Load all categories and walk up the parent chain to build the breadcrumb.
	all, err := model.Query[models.Category]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	byID := make(map[int64]models.Category, len(all))
	for _, c := range all {
		byID[c.ID] = c
	}

	target, ok := byID[id]
	if !ok {
		return web.Abort(404)
	}

	// Walk from the target up to the root.
	var path []models.Category
	seen := map[int64]bool{}
	cur := target
	for {
		if cur.ParentID == nil {
			path = append(path, cur)
			break
		}
		path = append(path, cur)
		if seen[cur.ID] {
			break
		}
		seen[cur.ID] = true
		parent, ok := byID[*cur.ParentID]
		if !ok {
			break
		}
		cur = parent
	}

	// Reverse so root is first (breadcrumb order).
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return web.JSON(path)
}
