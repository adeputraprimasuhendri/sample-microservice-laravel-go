package mediafiles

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
	MimeType   string  `json:"mime_type"`
	Sort       string  `json:"sort"`
	Page       int     `json:"page"`
}

func (f *indexQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Sort, rule.In("newest", "oldest", "name", "size", "sort_order")),
		rule.Field(&f.Page, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	q := indexQuery{Page: 1, Sort: "newest"}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.MediaFile]()

	if q.EntityType != nil {
		query = query.WhereEq("entity_type", *q.EntityType)
	}
	if q.EntityID != nil {
		query = query.WhereEq("entity_id", *q.EntityID)
	}
	if q.MimeType != "" {
		query = query.WhereContains("mime_type", q.MimeType)
	}

	switch q.Sort {
	case "sort_order":
		query = query.OrderBy("sort_order")
	case "name":
		query = query.OrderBy("original_name")
	case "size":
		query = query.OrderByDesc("size")
	case "oldest":
		query = query.Oldest()
	default:
		query = query.Latest()
	}

	files, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(files)
}
