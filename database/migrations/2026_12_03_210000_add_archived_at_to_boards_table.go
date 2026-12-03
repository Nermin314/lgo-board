package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addArchivedAtToBoardsTable(ctx context.Context) error {
	return schema.Alter(ctx, "boards", func(table *schema.Blueprint) {
		table.Timestamp("archived_at").Nullable()
	})
}
