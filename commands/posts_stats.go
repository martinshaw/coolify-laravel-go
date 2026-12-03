package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
)

type PostsStats struct{}

func (*PostsStats) Name() string        { return "posts:stats" }
func (*PostsStats) Description() string { return "Print post counts for Coolify / ops checks" }

func (*PostsStats) Run(ctx context.Context, c *console.Console) error {
	total, err := model.Query[models.Post]().Count(ctx)
	if err != nil {
		return fmt.Errorf("count posts: %w", err)
	}

	processed, err := model.Query[models.Post]().WhereNotNull("processed_at").Count(ctx)
	if err != nil {
		return fmt.Errorf("count processed posts: %w", err)
	}

	c.Successf("posts total=%d processed=%d pending=%d", total, processed, total-processed)

	return nil
}
