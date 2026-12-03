package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
	"app/workflows"
)

// WatchIdle starts the idle-archive watch for boards that don't have one,
// such as boards created before the watch existed. Safe to run again.
type WatchIdle struct{}

func (*WatchIdle) Name() string        { return "boards:watch-idle" }
func (*WatchIdle) Description() string { return "Start the idle-archive watch for every active board" }

func (*WatchIdle) Run(ctx context.Context, c *console.Console) error {
	boards, err := model.Query[models.Board]().WhereNull("archived_at").Get(ctx)
	if err != nil {
		return err
	}
	for _, b := range boards {
		if err := workflows.WatchIdle(ctx, b.ID); err != nil {
			return err
		}
	}
	c.Line(fmt.Sprintf("Watching %d boards.", len(boards)))

	return nil
}
