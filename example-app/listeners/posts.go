package listeners

import (
	"context"
	"log/slog"

	"app/events"
)

func LogPostCreated(ctx context.Context, e events.PostCreated) error {
	slog.InfoContext(ctx, "post created", "id", e.PostID, "title", e.Title)

	return nil
}
