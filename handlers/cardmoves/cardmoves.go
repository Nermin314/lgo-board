// Package cardmoves moves a card within or between columns.
package cardmoves

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/access"
	"app/kanban"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	card, err := model.Query[models.Card]().WhereEq("board_id", board.ID).FromRoute(r, "card")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[kanban.Move]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := kanban.MoveCard(r, board, card, form); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
