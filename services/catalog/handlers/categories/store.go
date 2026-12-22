package categories

import (
	"context"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type storeCategory struct {
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	ParentID  *int64 `json:"parent_id"`
	SortOrder *int64 `json:"sort_order"`
}

func (f *storeCategory) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Slug, rule.Required, rule.Max(255), rule.Func(validSlug)),
		rule.Field(&f.ParentID, model.Exists[models.Category]()),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[storeCategory]()
	if err != nil {
		return web.Fail(err)
	}

	cat := models.Category{
		Name:     form.Name,
		Slug:     form.Slug,
		ParentID: form.ParentID,
	}
	if form.SortOrder != nil {
		cat.SortOrder = *form.SortOrder
	}

	if err := model.Create(r, &cat); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("slug", "A category with this slug already exists.")
		}
		return web.Fail(err)
	}

	return web.JSON(cat).WithStatus(201)
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func validSlug(_ context.Context, field validation.Field) error {
	if !slugPattern.MatchString(field.String()) {
		return field.Fail("The :attribute must be a valid slug (lowercase alphanumeric and hyphens).")
	}
	return nil
}
