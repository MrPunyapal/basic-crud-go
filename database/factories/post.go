package factories

import (
	"html"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		Title:       fake.Words(5),
		Slug:        fake.Unique().Slug(),
		Description: fake.Sentence(),
		Content:     "<p>" + html.EscapeString(fake.Paragraph()) + "</p>",
		Tags:        new(db.NewJSON([]string{"Routing", "Validation"})),
	}
}).For("category", Category)

func Published(fake *factory.Faker, post *models.Post) {
	post.PublishedAt = new(fake.Now().AddDate(0, 0, -1))
}

func Featured(_ *factory.Faker, post *models.Post) {
	post.IsFeatured = true
}
