package merchantprofiles

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type indexQuery struct {
	Q    string `json:"q"`
	City string `json:"city"`
	Sort string `json:"sort"`
	Page int    `json:"page"`
}

func (f *indexQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Sort, rule.In("store_name", "newest", "oldest")),
		rule.Field(&f.Page, rule.Min(1)),
	)
}

func Index(r *web.Request) *web.Response {
	q := indexQuery{Page: 1, Sort: "newest"}
	if err := r.QueryInto(&q); err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.MerchantProfile]()

	if q.Q != "" {
		query = query.WhereContains("store_name", q.Q)
	}
	if q.City != "" {
		query = query.WhereEq("city", q.City)
	}

	switch q.Sort {
	case "store_name":
		query = query.OrderBy("store_name")
	case "oldest":
		query = query.Oldest()
	default:
		query = query.Latest()
	}

	profiles, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(profiles)
}
