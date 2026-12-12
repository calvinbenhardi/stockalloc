package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductsTable(ctx context.Context) error {
	return schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.String("sku").Unique()
		table.String("name")
		table.Integer("stock_on_hand").Default(0)
		table.Integer("reorder_threshold").Default(0)
		table.Timestamps()
	})
}
