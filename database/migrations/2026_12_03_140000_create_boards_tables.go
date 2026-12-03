package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBoardsTables(ctx context.Context) error {
	err := schema.Create(ctx, "boards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.String("name")
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "board_members", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("board_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("role")
		table.Timestamps()

		table.Unique("board_id", "user_id")
		table.Index("user_id")
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "columns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("board_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("position")
		table.Timestamps()

		table.Index("board_id", "position")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "cards", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("board_id").Constrained().CascadeOnDelete()
		table.ForeignID("column_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("body").Nullable()
		table.String("position")
		table.BigInteger("version").Default(1)
		table.Timestamps()

		table.Index("column_id", "position")
	})
}
