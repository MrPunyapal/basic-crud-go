package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Post struct {
	ID          int64              `json:"id"`
	Title       string             `json:"title"`
	Slug        string             `json:"slug"`
	Description string             `json:"description"`
	Content     string             `json:"content"`
	Image       *string            `json:"image"`
	CategoryID  int64              `json:"category_id"`
	Tags        *db.JSON[[]string] `json:"tags"`
	IsFeatured  bool               `json:"is_featured" db:",default"`
	PublishedAt *time.Time         `json:"published_at"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	DeletedAt   *time.Time         `json:"deleted_at"`

	Category *Category `json:"category,omitzero" model:"belongs_to,scope=Active"`
}

func QueryPost() *model.Builder[Post] {
	return model.Query[Post]().Scope(Post{}.Active)
}

func (Post) Active(query *model.Builder[Post]) *model.Builder[Post] {
	return query.WhereNull("deleted_at")
}
