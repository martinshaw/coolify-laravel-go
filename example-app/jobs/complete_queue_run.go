package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type CompleteQueueRun struct {
	QueueRunID int64
}

func (j CompleteQueueRun) Handle(ctx context.Context) error {
	run, err := model.Find[models.QueueRun](ctx, j.QueueRunID)
	if err != nil {
		return fmt.Errorf("find queue run %d: %w", j.QueueRunID, err)
	}

	started := date.Now(ctx)
	run.Status = "running"
	run.StartedAt = &started
	if err := model.Save(ctx, &run); err != nil {
		return fmt.Errorf("mark queue run %d running: %w", j.QueueRunID, err)
	}

	if err := event.Dispatch(ctx, events.QueueRunUpdated{
		QueueRunID: run.ID,
		Status:     run.Status,
	}); err != nil {
		return fmt.Errorf("dispatch queue run running: %w", err)
	}

	if config.From(ctx).App.Env != config.Testing {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}

	finished := date.Now(ctx)
	run.Status = "completed"
	run.FinishedAt = &finished
	if err := model.Save(ctx, &run); err != nil {
		return fmt.Errorf("mark queue run %d completed: %w", j.QueueRunID, err)
	}

	if err := event.Dispatch(ctx, events.QueueRunUpdated{
		QueueRunID: run.ID,
		Status:     run.Status,
	}); err != nil {
		return fmt.Errorf("dispatch queue run completed: %w", err)
	}

	return nil
}
