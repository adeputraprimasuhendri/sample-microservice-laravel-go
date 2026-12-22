package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductPricesTable(ctx context.Context) error {
	if err := schema.Create(ctx, "product_prices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.String("price_type")
		table.Decimal("amount", 12, 2)
		table.String("currency").Default("USD")
		table.Timestamps()

		table.Unique("product_id", "price_type")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.DropColumn("price")
	})
}
