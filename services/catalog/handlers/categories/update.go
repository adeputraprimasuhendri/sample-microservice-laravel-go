package categories

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type updateCategory struct {
	Name      validation.Sometimes[string] `json:"name"`
	Slug      validation.Sometimes[string] `json:"slug"`
	ParentID  validation.Sometimes[*int64] `json:"parent_id"`
	SortOrder validation.Sometimes[int64]  `json:"sort_order"`
}

func (f *updateCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255)),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func Update(r *web.Request) *web.Response {
	cat, err := model.FromRoute[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updateCategory]()
	if err != nil {
		return web.Fail(err)
	}

	// Cycle protection: if parent_id is being changed, ensure the new parent
	// is not the category itself or any of its descendants.
	if form.ParentID.Present {
		newParentID := form.ParentID.Value
		if newParentID != nil {
			if *newParentID == cat.ID {
				return web.Invalid("parent_id", "A category cannot be its own parent.")
			}

			if cycle, err := wouldCycle(r, cat.ID, *newParentID); err != nil {
				return web.Fail(err)
			} else if cycle {
				return web.Invalid("parent_id", "Moving here would create a cycle.")
			}
		}
	}

	values := db.Values{
		"name":       form.Name,
		"slug":       form.Slug,
		"parent_id":  form.ParentID,
		"sort_order": form.SortOrder,
	}

	if err := model.Update(r, &cat, values); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("slug", "A category with this slug already exists.")
		}
		return web.Fail(err)
	}

	return web.JSON(cat)
}

// wouldCycle checks whether making newParentID the parent of categoryID
// would create a cycle by walking up the ancestor chain from newParentID.
func wouldCycle(r *web.Request, categoryID, newParentID int64) (bool, error) {
	all, err := model.Query[models.Category]().Get(r)
	if err != nil {
		return false, err
	}

	byID := make(map[int64]models.Category, len(all))
	for _, c := range all {
		byID[c.ID] = c
	}

	cur := newParentID
	seen := map[int64]bool{}
	for {
		if cur == categoryID {
			return true, nil
		}
		if seen[cur] {
			return false, nil
		}
		seen[cur] = true
		parent, ok := byID[cur]
		if !ok || parent.ParentID == nil {
			return false, nil
		}
		cur = *parent.ParentID
	}
}
