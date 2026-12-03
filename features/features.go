// Package features defines the app's feature flags.
package features

import (
	"context"

	"go.laravel.com/feature"
	"go.laravel.com/lottery"

	"app/models"
)

// Labels is the palette card labels may use.
var Labels = []string{"red", "amber", "green", "blue", "violet"}

// CardLabels gives a board coloured card labels. It's rolling out to one
// board in four; a board's owner can also switch it on or off for their board.
var CardLabels = feature.Define("card-labels", func(ctx context.Context, board *models.Board) (bool, error) {
	return lottery.Odds(1, 4).Draw(ctx), nil
})

var All = []feature.Definition{CardLabels}
