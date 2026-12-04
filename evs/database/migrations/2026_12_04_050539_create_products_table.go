package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("sku").Unique().Nullable()
		table.String("partner_sku").Unique().Nullable()
		table.String("product_name").Nullable()
		table.String("asset_type").Nullable()
		table.Boolean("has_serial").Default(false)
		table.Boolean("has_expiration").Default(false)
		table.String("color").Nullable()
		table.String("size").Nullable()
		table.Text("description").Nullable()
		table.Boolean("is_expiry_date").Default(false)
		table.String("outbound_type").Nullable()
		table.Boolean("is_attribute").Default(false)
		table.Boolean("is_lot_number").Default(false)
		table.Boolean("is_tracking_serial").Default(false)
		table.Boolean("is_physical").Default(false)
		table.Boolean("is_discreet").Default(false)
		table.Integer("num_days_warning_exp_date").Nullable()
		table.Integer("num_days_export_before_exp_date").Nullable()
		table.String("packing_note").Nullable()
		table.Text("avatar_url").Nullable()
		table.String("parent_partner_sku").Nullable()
		table.String("hs_code").Nullable()
		table.String("country_of_origin").Nullable()
		table.String("ref_code").Nullable()
		table.Boolean("is_active").Default(true)
		table.JSONB("units").Default("[]")
		table.JSONB("categories").Default("[]")

		table.Timestamps()
	})
}
