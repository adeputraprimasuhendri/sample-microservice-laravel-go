package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMerchantIDToProducts(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.BigInteger("merchant_id").Default(0)
		table.Index("merchant_id")
	})
}
