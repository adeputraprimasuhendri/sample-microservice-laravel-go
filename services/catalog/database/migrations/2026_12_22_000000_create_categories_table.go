package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.Text("name")
		table.Text("slug").Unique()
		table.ForeignID("parent_id").Nullable().References("categories").RestrictOnDelete()
		table.Integer("sort_order").Default(0)
		table.Timestamps()

		table.Index("parent_id")
	})
}
