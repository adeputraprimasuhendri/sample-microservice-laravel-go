package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMerchantProfilesTable(ctx context.Context) error {
	return schema.Create(ctx, "merchant_profiles", func(table *schema.Blueprint) {
		table.ID()
		table.String("store_name")
		table.Text("description").Nullable()
		table.String("phone").Nullable()
		table.Text("address").Nullable()
		table.String("city").Nullable()
		table.String("province").Nullable()
		table.String("postal_code").Nullable()
		table.Timestamps()
	})
}
