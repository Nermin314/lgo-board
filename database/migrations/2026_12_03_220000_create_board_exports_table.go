package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBoardExportsTable(ctx context.Context) error {
	return schema.Create(ctx, "board_exports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("board_id").Constrained().CascadeOnDelete()
		table.ForeignID("requested_by").References("users").CascadeOnDelete()
		table.String("status")
		table.Integer("cards").Default(0)
		table.Timestamps()

		table.Index("board_id", "requested_by")
	})
}
