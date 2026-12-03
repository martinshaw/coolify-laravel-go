package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var QueueRun = factory.New(func(fake *factory.Faker) models.QueueRun {
	return models.QueueRun{
		Status:  "pending",
		Message: fake.Sentence(),
	}
})

func Completed(fake *factory.Faker, run *models.QueueRun) {
	now := fake.Now()
	run.Status = "completed"
	run.StartedAt = &now
	run.FinishedAt = &now
}
