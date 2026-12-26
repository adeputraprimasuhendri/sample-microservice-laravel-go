package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addEntityToMediaFiles(ctx context.Context) error {
	return schema.Alter(ctx, "media_files", func(table *schema.Blueprint) {
		table.String("entity_type").Nullable()
		table.BigInteger("entity_id").Nullable()
		table.Integer("sort_order").Default(0)

		table.Index("entity_type", "entity_id")
	})
}
