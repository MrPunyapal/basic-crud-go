package posts

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type postInput struct {
	PostID      int64    `json:"-"`
	Title       string   `json:"title"`
	Slug        string   `json:"slug"`
	Description string   `json:"description"`
	Content     string   `json:"content"`
	CategoryID  int64    `json:"category_id"`
	Tags        []string `json:"tags"`
	IsFeatured  bool     `json:"is_featured"`
	PublishedAt string   `json:"published_at"`
}

func (f *postInput) Rules() validation.Rules {
	unique := model.Unique[models.Post]("slug")
	if f.PostID > 0 {
		unique = unique.Ignore(f.PostID)
	}
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(100)),
		rule.Field(&f.Slug, rule.Required, rule.Max(120), rule.Regex(`^[A-Za-z0-9_-]+$`), unique),
		rule.Field(&f.Description, rule.Required),
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.CategoryID, rule.Required, model.Exists[models.Category]("id").Where("deleted_at", nil)),
		rule.Field(&f.Tags, rule.Max(3), rule.Each(rule.Max(20))),
		rule.Field(&f.PublishedAt, rule.DateFormat("2006-01-02T15:04", timeLayoutISO8601)),
	)
}

const timeLayoutISO8601 = "2006-01-02T15:04:05Z07:00"
