package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/demos"
	"app/handlers/posts"
	"app/handlers/queuedemos"
	"app/handlers/queueruns"
	"app/handlers/reverbdemos"
	"app/handlers/reverbpings"
	"app/handlers/ssrdemos"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Resource("posts", routing.Resource{
		Index:   posts.Index,
		Create:  posts.Create,
		Store:   posts.Store,
		Show:    posts.Show,
		Edit:    posts.Edit,
		Update:  posts.Update,
		Destroy: posts.Destroy,
	})

	route.Get("/demos", demos.Index).Name("demos.index")
	route.Get("/demos/ssr", ssrdemos.Show).Name("demos.ssr")
	route.Get("/demos/reverb", reverbdemos.Show).Name("demos.reverb")
	route.Post("/demos/reverb/pings", reverbpings.Store).Name("demos.reverb.pings.store")
	route.Get("/demos/queue", queuedemos.Show).Name("demos.queue")
	route.Post("/demos/queue/runs", queueruns.Store).Name("demos.queue.runs.store")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
