package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductSpecsTable(ctx context.Context) error {
	return schema.Create(ctx, "product_specs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().CascadeOnDelete()
		table.ForeignID("spec_type_id").Constrained().RestrictOnDelete()
		table.Text("value")
		table.Timestamps()

		table.Unique("product_id", "spec_type_id")
		table.Index("spec_type_id")
	})
}
