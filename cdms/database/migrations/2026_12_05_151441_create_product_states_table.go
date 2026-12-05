package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductStatesTable(ctx context.Context) error {
	return schema.Create(ctx, "product_states", func(table *schema.Blueprint) {
		table.BigInteger("product_id").Primary()
		table.Integer("latest_version")
		table.String("list_hash")
		table.String("full_hash")
		table.Timestamps()
	})
}
