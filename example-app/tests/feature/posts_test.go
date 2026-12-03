package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/tests"
)

func TestUsersCanListPosts(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get("/posts").
		AssertOK().
		AssertInertia("Posts/Index").
		AssertProp("posts.0.id", post.ID).
		AssertProp("posts.0.title", post.Title)
}

func TestUsersCanViewAPost(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Get(fmt.Sprintf("/posts/%d", post.ID)).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.id", post.ID).
		AssertProp("post.title", post.Title)
}

func TestUsersCanCreateAPost(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	dispatched := eventtest.New(client)

	client.Post("/posts", url.Values{
		"title": {"Hello Laravel Go"},
		"body":  {"A demo post body."},
	})

	post, err := model.Query[models.Post]().WhereEq("title", "Hello Laravel Go").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Get(fmt.Sprintf("/posts/%d", post.ID)).
		AssertOK().
		AssertInertia("Posts/Show").
		AssertProp("post.title", "Hello Laravel Go")

	client.AssertDatabaseHas("posts", db.Values{
		"id":    post.ID,
		"title": "Hello Laravel Go",
		"body":  "A demo post body.",
	})

	dispatched.AssertDispatched(func(e events.PostCreated) bool {
		return e.PostID == post.ID && e.Title == "Hello Laravel Go"
	})

	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessPost]) bool {
		return job.Job.PostID == post.ID
	})
}

func TestPostCreateValidatesRequiredFields(t *testing.T) {
	client := tests.New(t)

	client.From("/posts/create").
		Post("/posts", url.Values{}).
		AssertRedirectBackWithErrors("title", "body")
}

func TestUsersCanUpdateAPost(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Put(fmt.Sprintf("/posts/%d", post.ID), url.Values{
		"title": {"Updated title"},
		"body":  {"Updated body"},
	}).AssertRedirectToRoute("posts.show", "post", post.ID)

	client.AssertDatabaseHas("posts", db.Values{
		"id":    post.ID,
		"title": "Updated title",
		"body":  "Updated body",
	})
}

func TestUsersCanDeleteAPost(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)

	client.Delete(fmt.Sprintf("/posts/%d", post.ID)).
		AssertRedirectToRoute("posts.index")

	client.AssertDatabaseMissing("posts", db.Values{"id": post.ID})
}

func TestProcessPostJobMarksPostProcessed(t *testing.T) {
	client := tests.New(t)
	post := client.Create(factories.Post)
	dispatched := eventtest.New(client)

	client.Attempt(jobs.ProcessPost{PostID: post.ID}).AssertSucceeded()

	updated, err := model.Find[models.Post](client.Context(), post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ProcessedAt == nil {
		t.Fatal("expected processed_at to be set")
	}

	dispatched.AssertDispatched(func(e events.PostProcessed) bool {
		return e.PostID == post.ID
	})
}

func TestLogPostCreatedListener(t *testing.T) {
	client := tests.New(t)

	err := listeners.LogPostCreated(client.Context(), events.PostCreated{
		PostID: 42,
		Title:  "Listener demo",
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPostsStatsCommand(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Post)
	client.Create(factories.Post.State(factories.Processed))

	client.Command("posts:stats").
		AssertSuccessful().
		AssertErrorOutputContains("posts total=2 processed=1 pending=1")
}
