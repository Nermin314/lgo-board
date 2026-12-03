package migrations

import (
	"context"

	"go.laravel.com/feature"
	"go.laravel.com/schema"
)

// addLabelsToCardsTable adds card labels and the table that stores each
// board's value of the card-labels feature flag.
func addLabelsToCardsTable(ctx context.Context) error {
	if err := feature.CreateTable(ctx); err != nil {
		return err
	}

	return schema.Alter(ctx, "cards", func(table *schema.Blueprint) {
		table.JSON("labels").Nullable()
	})
}
