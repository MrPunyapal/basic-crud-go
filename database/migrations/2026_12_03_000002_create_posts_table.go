package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	dialect := db.From(ctx).Dialect()

	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title").Length(100)
		table.String("slug").Length(120).Unique()
		table.Text("description")
		table.Text("content")
		table.String("image").Nullable()
		table.ForeignID("category_id").Constrained().RestrictOnDelete()
		table.JSON("tags").Nullable()
		table.Boolean("is_featured").Default(false)
		table.Timestamp("published_at").Nullable()
		table.Timestamps()
		table.Timestamp("deleted_at").Nullable()

		table.Index("category_id")
		table.Index("deleted_at", "created_at", "id")
		table.Index("deleted_at", "published_at")
		table.Index("image", "deleted_at", "published_at")
		table.Check("posts_title_length", "length(title) BETWEEN 1 AND 100")
		table.Check("posts_slug_length", "length(slug) BETWEEN 1 AND 120")

		switch dialect {
		case db.SQLite:
			table.Check("posts_slug_ascii", "slug NOT GLOB '*[^A-Za-z0-9_-]*'")
			table.Check("posts_featured_boolean", "is_featured IN (0, 1)")
			table.Check("posts_tags_array", "tags IS NULL OR CASE WHEN json_valid(tags) THEN json_type(tags) = 'array' AND json_array_length(tags) <= 3 ELSE FALSE END")
		case db.Postgres:
			table.Check("posts_slug_ascii", "slug ~ '^[A-Za-z0-9_-]+$'")
			table.Check("posts_tags_array", "tags IS NULL OR CASE WHEN json_typeof(tags) = 'array' THEN json_array_length(tags) <= 3 ELSE FALSE END")
		}
	})
}
