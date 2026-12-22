package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSpecTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "spec_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("data_type").Default("text")
		table.String("unit").Nullable()
		table.Timestamps()
	})
}
