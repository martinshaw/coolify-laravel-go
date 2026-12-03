package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestDemosIndexRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/demos").AssertOK().AssertInertia("Demos/Index")
}

func TestSsrDemoRendersConfigAndMarker(t *testing.T) {
	client := tests.New(t)

	client.Get("/demos/ssr").
		AssertOK().
		AssertInertia("Demos/Ssr").
		AssertProp("ssrEnabled", false).
		AssertProp("ssrURL", "http://127.0.0.1:13714")
}

func TestReverbDemoRendersBroadcastConfig(t *testing.T) {
	client := tests.New(t)

	client.Get("/demos/reverb").
		AssertOK().
		AssertInertia("Demos/Reverb").
		AssertProp("broadcastConnection", "discard")
}

func TestReverbPingDispatchesBroadcastEvent(t *testing.T) {
	client := tests.New(t)
	dispatched := eventtest.New(client)

	client.Post("/demos/reverb/pings", url.Values{
		"message": {"Hello Reverb"},
	}).AssertRedirect("/demos/reverb")

	dispatched.AssertDispatched(func(e events.DemoPing) bool {
		return e.Message == "Hello Reverb"
	})
}

func TestReverbPingValidatesMessage(t *testing.T) {
	client := tests.New(t)

	client.From("/demos/reverb").
		Post("/demos/reverb/pings", url.Values{}).
		AssertRedirectBackWithErrors("message")
}

func TestQueueDemoListsRuns(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.QueueRun)

	client.Get("/demos/queue").
		AssertOK().
		AssertInertia("Demos/Queue").
		AssertProp("runs.0.id", run.ID).
		AssertProp("runs.0.status", "pending")
}

func TestQueueRunDispatchPushesJob(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)

	client.Post("/demos/queue/runs", url.Values{
		"message": {"Process me"},
	}).AssertRedirect("/demos/queue")

	run, err := model.Query[models.QueueRun]().WhereEq("message", "Process me").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("queue_runs", db.Values{
		"id":     run.ID,
		"status": "pending",
	})

	queued.AssertPushed(func(job queuetest.Job[jobs.CompleteQueueRun]) bool {
		return job.Job.QueueRunID == run.ID
	})
}

func TestCompleteQueueRunJobTransitionsStatus(t *testing.T) {
	client := tests.New(t)
	run := client.Create(factories.QueueRun)
	dispatched := eventtest.New(client)

	client.Attempt(jobs.CompleteQueueRun{QueueRunID: run.ID}).AssertSucceeded()

	updated, err := model.Find[models.QueueRun](client.Context(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "completed" {
		t.Fatalf("status = %q, want completed", updated.Status)
	}
	if updated.StartedAt == nil || updated.FinishedAt == nil {
		t.Fatal("expected started_at and finished_at")
	}

	dispatched.AssertDispatched(func(e events.QueueRunUpdated) bool {
		return e.QueueRunID == run.ID && e.Status == "completed"
	})
}
