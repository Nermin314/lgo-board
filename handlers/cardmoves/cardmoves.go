// Package cardmoves moves a card within or between columns.
package cardmoves

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/activity"
	"app/handlers/access"
	"app/models"
	"app/ordering"
)

// Stale is the message when the neighbours the client saw have moved.
const Stale = "The board changed while you were dragging. It's been refreshed."

// Move says where the card lands: in ColumnID, between the cards PrevID
// (above) and NextID (below). Either may be omitted at the ends.
type Move struct {
	ColumnID int64  `json:"column_id"`
	PrevID   *int64 `json:"prev_id"`
	NextID   *int64 `json:"next_id"`
}

func (f *Move) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ColumnID, rule.Required))
}

// Update moves the card. Moves don't check the card's version: if two people
// drag the same card, the last drop wins, which is harmless.
func Update(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	card, err := model.Query[models.Card]().WhereEq("board_id", board.ID).FromRoute(r, "card")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Move]()
	if err != nil {
		return web.Fail(err)
	}
	column, err := model.Query[models.Column]().WhereEq("board_id", board.ID).WhereEq("id", form.ColumnID).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("column_id", "That column isn't on this board.")
	}
	if err != nil {
		return web.Fail(err)
	}

	lo, err := neighbour(r, form.ColumnID, card.ID, form.PrevID)
	if err != nil {
		return web.Fail(err)
	}
	hi, err := neighbour(r, form.ColumnID, card.ID, form.NextID)
	if err != nil {
		return web.Fail(err)
	}
	position, err := ordering.Between(lo, hi)
	if err != nil {
		return web.Invalid("card", Stale)
	}
	if err := model.Update(r, &card, db.Values{"column_id": form.ColumnID, "position": position}); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, "moved “"+card.Title+"” to "+column.Name)

	return web.Back()
}

func stale() error {
	return &web.InputError{Fields: validation.Errors{{Field: "card", Messages: []string{Stale}}}}
}

// neighbour returns the position of card id in the column, or "" for none.
// A neighbour that left the column, or is the moved card itself, means the
// client's view is stale.
func neighbour(r *web.Request, columnID, moving int64, id *int64) (string, error) {
	if id == nil {
		return "", nil
	}
	if *id == moving {
		return "", stale()
	}
	c, err := model.Query[models.Card]().WhereEq("column_id", columnID).WhereEq("id", *id).First(r)
	if db.IsNotFound(err) {
		return "", stale()
	}

	return c.Position, err
}
