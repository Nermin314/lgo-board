// Package columnmoves reorders a board's columns.
package columnmoves

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/activity"
	"app/handlers/access"
	"app/models"
	"app/ordering"
)

const stale = "The board changed while you were dragging. It's been refreshed."

func invalid(message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: "column", Messages: []string{message}}}}
}

// Move places the column between PrevID (left) and NextID (right).
type Move struct {
	PrevID *int64 `json:"prev_id"`
	NextID *int64 `json:"next_id"`
}

func Update(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	column, err := model.Query[models.Column]().WhereEq("board_id", board.ID).FromRoute(r, "column")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Move]()
	if err != nil {
		return web.Fail(err)
	}
	lo, err := position(r, board.ID, column.ID, form.PrevID)
	if err != nil {
		return web.Fail(err)
	}
	hi, err := position(r, board.ID, column.ID, form.NextID)
	if err != nil {
		return web.Fail(err)
	}
	pos, err := ordering.Between(lo, hi)
	if err != nil {
		return web.Invalid("column", stale)
	}
	if err := model.Update(r, &column, db.Values{"position": pos}); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, "moved the column “"+column.Name+"”")

	return web.Back()
}

func position(r *web.Request, boardID, moving int64, id *int64) (string, error) {
	if id == nil {
		return "", nil
	}
	if *id == moving {
		return "", invalid("A column can't move next to itself.")
	}
	c, err := model.Query[models.Column]().WhereEq("board_id", boardID).WhereEq("id", *id).First(r)
	if db.IsNotFound(err) {
		return "", invalid(stale)
	}

	return c.Position, err
}
