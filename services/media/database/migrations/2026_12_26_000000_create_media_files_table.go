package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMediaFilesTable(ctx context.Context) error {
	return schema.Create(ctx, "media_files", func(table *schema.Blueprint) {
		table.ID()
		table.String("disk")
		table.String("bucket")
		table.String("path")
		table.String("filename")
		table.String("original_name")
		table.String("mime_type")
		table.BigInteger("size")
		table.Timestamps()

		table.Index("disk")
		table.Index("bucket")
		table.Index("mime_type")
	})
}
