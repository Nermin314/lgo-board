package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/workflow"
)

// createBoardInvitesTable adds invites and the workflow tables that carry each
// invite's run (send the email, wait up to 7 days for an answer).
func createBoardInvitesTable(ctx context.Context) error {
	if err := workflow.CreateTables(ctx); err != nil {
		return err
	}

	return schema.Create(ctx, "board_invites", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("board_id").Constrained().CascadeOnDelete()
		table.String("email")
		table.String("role")
		table.ForeignID("invited_by").References("users").CascadeOnDelete()
		table.String("status")
		table.ForeignID("accepted_by").Nullable().References("users").NullOnDelete()
		table.UUID("run_id").Nullable()
		table.Timestamp("expires_at")
		table.Timestamps()

		table.Index("board_id", "status")
	})
}
