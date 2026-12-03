package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "2026_12_03_000001_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_03_000002_create_posts_table", Run: createPostsTable},
	{Name: "2026_12_03_000003_index_active_post_titles", Run: indexActivePostTitles},
}
