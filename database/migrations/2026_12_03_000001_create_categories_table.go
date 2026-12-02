package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriesTable(ctx context.Context) error {
	return schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Unique()
		table.Timestamp("deleted_at").Nullable()
		table.Timestamps()
	})
}
