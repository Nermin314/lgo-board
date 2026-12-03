package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "activities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("board_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("summary")
		table.Timestamps()

		table.Index("board_id", "id")
	})
}
