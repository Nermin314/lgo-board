package workflows

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/models"
)

// IdleAfter is how long a board may go without changes before it's archived.
const IdleAfter = 30 * 24 * time.Hour

// ArchiveIdleBoard watches one board for as long as it's in use. Each time
// it wakes, it checks the board's last change: idle for IdleAfter → archive
// it; otherwise sleep until IdleAfter after that change. So changes never
// need to reset a timer, they only push the next wake-up later.
type ArchiveIdleBoard struct {
	BoardID int64 `json:"board_id"`
}

func (ArchiveIdleBoard) WorkflowName() string {
	return "boards.archive-idle"
}

// WatchIdle starts the board's idle watch unless one is already running.
func WatchIdle(ctx context.Context, boardID int64) error {
	_, err := workflow.Attribute("board", fmt.Sprint(boardID)).
		StartOnce(ctx, fmt.Sprintf("boards.%d.idle", boardID), ArchiveIdleBoard{BoardID: boardID})

	return err
}

type idleCheck struct {
	Archived bool      `json:"archived"`
	Stop     bool      `json:"stop"`
	WakeAt   time.Time `json:"wake_at"`
}

func (w ArchiveIdleBoard) Handle(run *workflow.Run) (string, error) {
	for i := 1; ; i++ {
		check, err := run.Step(fmt.Sprintf("check %d", i), w.check)
		switch {
		case err != nil:
			return "", err
		case check.Archived:
			return "archived", nil
		case check.Stop:
			return "stopped", nil
		}
		if err := run.SleepUntil(check.WakeAt, workflow.Named(fmt.Sprintf("idle wait %d", i))); err != nil {
			return "", err
		}
	}
}

// check archives the board if it has been idle long enough, or says when
// to look again. A deleted or already archived board ends the watch.
func (w ArchiveIdleBoard) check(ctx context.Context) (idleCheck, error) {
	board, err := model.Find[models.Board](ctx, w.BoardID)
	if db.IsNotFound(err) || (err == nil && board.ArchivedAt != nil) {
		return idleCheck{Stop: true}, nil
	}
	if err != nil {
		return idleCheck{}, err
	}
	last := board.CreatedAt
	latest, err := model.Query[models.Activity]().WhereEq("board_id", w.BoardID).OrderByDesc("id").First(ctx)
	if err == nil && latest.CreatedAt.After(last) {
		last = latest.CreatedAt
	} else if err != nil && !db.IsNotFound(err) {
		return idleCheck{}, err
	}

	now := date.Now(ctx)
	if wake := last.Add(IdleAfter); now.Before(wake) {
		return idleCheck{WakeAt: wake}, nil
	}
	n, err := db.Table("boards").WhereEq("id", w.BoardID).WhereNull("archived_at").Update(ctx, db.Values{"archived_at": now})

	return idleCheck{Archived: n == 1, Stop: true}, err
}
