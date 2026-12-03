package queuedemos

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	runs, err := model.Query[models.QueueRun]().Latest("created_at").OrderByDesc("id").Limit(20).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Demos/Queue", inertia.Props{
		"queueConnection": config.From(r).Queue.Default,
		"runs":            inertia.Live(runs, events.QueueRunUpdated{}),
	})
}
