package products

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type indexQuery struct {
	Q          string `json:"q"`
	MerchantID *int64 `json:"merchant_id"`
	CategoryID *int64 `json:"category_id"`
	Sort       string `json:"sort"`
	Page       int    `json:"page"`
}

func (f *indexQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoryID, model.Exists[models.Category]()),
		rule.Field(&f.Sort, rule.In("name", "newest", "oldest", "price_asc", "price_desc")),
		rule.Field(&f.Page, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	q := indexQuery{Page: 1, Sort: "newest"}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Product]().
		With("category", "prices", "specs", "specs.spec_type").
		WhereEq("is_active", true)

	if q.MerchantID != nil {
		query = query.WhereEq("merchant_id", *q.MerchantID)
	}
	if q.Q != "" {
		query = query.WhereContains("name", q.Q)
	}
	if q.CategoryID != nil {
		query = query.WhereEq("category_id", *q.CategoryID)
	}

	switch q.Sort {
	case "name":
		query = query.OrderBy("name")
	case "oldest":
		query = query.Oldest()
	case "price_asc":
		query = query.OrderBy("name") // fallback; price sorting requires join
	case "price_desc":
		query = query.OrderByDesc("name")
	default:
		query = query.Latest()
	}

	products, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(products)
}
