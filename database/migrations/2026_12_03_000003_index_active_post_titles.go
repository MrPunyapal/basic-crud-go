package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func indexActivePostTitles(ctx context.Context) error {
	return schema.Alter(ctx, "posts", func(table *schema.Blueprint) {
		table.Index("deleted_at", "title")
	})
}
