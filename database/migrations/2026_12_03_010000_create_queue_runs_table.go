package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createQueueRunsTable(ctx context.Context) error {
	return schema.Create(ctx, "queue_runs", func(table *schema.Blueprint) {
		table.ID()
		table.String("status")
		table.String("message")
		table.Timestamp("started_at").Nullable()
		table.Timestamp("finished_at").Nullable()
		table.Timestamps()
	})
}
