package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		Title: fake.Sentence(),
		Body:  fake.Paragraph(),
	}
})

func Processed(fake *factory.Faker, post *models.Post) {
	processedAt := fake.Now().AddDate(0, 0, -1)
	post.ProcessedAt = &processedAt
}
