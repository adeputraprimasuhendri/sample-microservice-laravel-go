package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("category_id").Constrained().RestrictOnDelete()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Decimal("price", 12, 2)
		table.String("sku").Unique()
		table.Integer("stock_quantity").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Index("category_id")
		table.Index("is_active")
	})
}
