package models

import (
	"time"

	"go.laravel.com/model"
)

type Category struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	Posts []Post `json:"posts,omitzero" model:"has_many,scope=Active"`
}

func QueryCategory() *model.Builder[Category] {
	return model.Query[Category]().Scope(Category{}.Active)
}

func (Category) Active(query *model.Builder[Category]) *model.Builder[Category] {
	return query.WhereNull("deleted_at")
}
