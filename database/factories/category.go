package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Category = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{
		Title: fake.Unique().Slug(),
	}
})
