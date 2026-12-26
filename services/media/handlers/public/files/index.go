package files

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type indexQuery struct {
	EntityType *string `json:"entity_type"`
	EntityID   *int64  `json:"entity_id"`
	Sort       string  `json:"sort"`
	Page       int     `json:"page"`
}

func (f *indexQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EntityType, rule.Required),
		rule.Field(&f.EntityID, rule.Required),
		rule.Field(&f.Sort, rule.In("newest", "oldest", "sort_order")),
		rule.Field(&f.Page, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	q := indexQuery{Page: 1, Sort: "sort_order"}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.MediaFile]().
		WhereEq("entity_type", *q.EntityType).
		WhereEq("entity_id", *q.EntityID)

	switch q.Sort {
	case "newest":
		query = query.Latest()
	case "oldest":
		query = query.Oldest()
	default:
		query = query.OrderBy("sort_order")
	}

	files, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(files)
}
