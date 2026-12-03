package jobs

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type ProcessPost struct {
	PostID int64
}

func (j ProcessPost) Handle(ctx context.Context) error {
	post, err := model.Find[models.Post](ctx, j.PostID)
	if err != nil {
		return fmt.Errorf("find post %d: %w", j.PostID, err)
	}

	now := date.Now(ctx)
	post.ProcessedAt = &now

	if err := model.Save(ctx, &post); err != nil {
		return fmt.Errorf("mark post %d processed: %w", j.PostID, err)
	}

	if err := event.Dispatch(ctx, events.PostProcessed{PostID: post.ID}); err != nil {
		return fmt.Errorf("dispatch post processed: %w", err)
	}

	return nil
}
