package seeders

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "demo", Run: demo},
}

var categories = []struct{ title, slug string }{
	{"Laravel", "laravel"},
	{"PHP", "php"},
	{"JavaScript", "javascript"},
	{"Vue.js", "vue"},
	{"React.js", "react"},
	{"Angular.js", "angular"},
	{"Java", "java"},
	{"C#", "c-sharp"},
	{"C++", "cpp"},
	{"Python", "python"},
}

func database(ctx context.Context) error {
	for _, category := range categories {
		if _, _, err := model.FirstOrCreate[models.Category](ctx, db.Values{"title": category.title}, nil); err != nil {
			return fmt.Errorf("seed category %s: %w", category.title, err)
		}
	}
	return nil
}

func demo(ctx context.Context) error {
	if err := database(ctx); err != nil {
		return err
	}

	titles := []string{
		"Getting started with %s",
		"Creating your first %s project",
		"Testing a %s application",
		"Understanding the %s ecosystem",
		"Patterns for maintaining %s projects",
		"Frequently asked questions about %s",
	}

	for _, spec := range categories {
		category, err := model.Query[models.Category]().WhereEq("title", spec.title).First(ctx)
		if err != nil {
			return fmt.Errorf("load demo category %s: %w", spec.title, err)
		}
		if category.DeletedAt != nil {
			continue
		}

		for i, title := range titles {
			slug := fmt.Sprintf("demo-%s-%d", spec.slug, i+1)
			var publishedAt *time.Time
			if i%3 != 2 {
				publishedAt = new(date.Now(ctx).UTC().AddDate(0, 0, -i-1))
			}
			_, _, err := model.FirstOrCreate[models.Post](ctx, db.Values{"slug": slug}, db.Values{
				"title":        fmt.Sprintf(title, category.Title),
				"description":  fmt.Sprintf("A practical introduction for developers learning %s.", category.Title),
				"content":      "<p>Use this example post to explore the editor, categories, and publication filters.</p>",
				"category_id":  category.ID,
				"tags":         db.NewJSON([]string{"Routing", "Validation"}),
				"is_featured":  i == 0,
				"published_at": publishedAt,
			})
			if err != nil {
				return fmt.Errorf("seed post %s: %w", slug, err)
			}
		}
	}
	return nil
}
