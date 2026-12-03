package migrations

import (
	"context"

	"go.laravel.com/db"
)

// backfillCardLabels gives cards made before labels an empty list: the
// model's db.JSON field can't read NULL, so those boards failed to load.
func backfillCardLabels(ctx context.Context) error {
	_, err := db.Table("cards").WhereNull("labels").Update(ctx, db.Values{"labels": "[]"})

	return err
}
