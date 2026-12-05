package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductVersionsTable(ctx context.Context) error {
	return schema.Create(ctx, "product_versions", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("product_id").Index()
		table.Integer("version")
		table.String("list_hash")
		table.String("full_hash")
		table.JSONB("snapshot")
		table.Enum("source", "polling", "webhook", "excel")
		table.String("source_ref").Nullable()
		table.Unique("product_id", "version")
		table.Timestamps()
	})
}
