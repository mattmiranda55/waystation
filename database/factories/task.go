package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Note = factory.New(func(fake *factory.Faker) models.Note {
	return models.Note{Body: fake.Paragraph()}
}).For("contact", Contact)

var Task = factory.New(func(fake *factory.Faker) models.Task {
	return models.Task{
		Type:  models.TodoTask,
		Title: fake.Sentence(),
	}
}).For("assignee", User)

func Completed(fake *factory.Faker, task *models.Task) {
	task.CompletedAt = new(fake.Past(24 * time.Hour))
}
