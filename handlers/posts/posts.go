package posts

import (
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/jobs"
	"app/models"
)

type PostForm struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func (f *PostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	posts, err := model.Query[models.Post]().Latest("created_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Index", inertia.Props{
		"posts": inertia.Live(posts, events.PostCreated{}, events.PostProcessed{}),
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Posts/Create", nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	post := models.Post{
		Title: form.Title,
		Body:  form.Body,
	}
	if err := model.Create(r, &post); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.PostCreated{PostID: post.ID, Title: post.Title}); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.ProcessPost{PostID: post.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post created.")

	return web.RedirectRoute("posts.show", "post", &post)
}

func Show(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Show", inertia.Props{
		"post": inertia.Live(post, events.PostProcessed{}),
	})
}

func Edit(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Posts/Edit", inertia.Props{"post": post})
}

func Update(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PostForm]()
	if err != nil {
		return web.Fail(err)
	}

	post.Title = form.Title
	post.Body = form.Body

	if err := model.Save(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post updated.")

	return web.RedirectRoute("posts.show", "post", &post)
}

func Destroy(r *web.Request) *web.Response {
	post, err := model.FromRoute[models.Post](r, "post")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &post); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Post deleted.")

	return web.RedirectRoute("posts.index")
}
