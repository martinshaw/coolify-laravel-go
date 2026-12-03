package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPostsTable(ctx context.Context) error {
	return schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("title")
		table.Text("body")
		table.Timestamp("processed_at").Nullable()
		table.Timestamps()
	})
}
