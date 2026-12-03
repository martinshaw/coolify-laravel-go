package queueruns

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

type RunForm struct {
	Message string `json:"message"`
}

func (f *RunForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RunForm]()
	if err != nil {
		return web.Fail(err)
	}

	run := models.QueueRun{
		Status:  "pending",
		Message: form.Message,
	}
	if err := model.Create(r, &run); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.CompleteQueueRun{QueueRunID: run.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Queue run dispatched. Watch status move pending → running → completed.")

	return web.Redirect("/demos/queue")
}
