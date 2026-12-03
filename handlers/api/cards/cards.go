// Package cards is the JSON API for the cards on a board.
package cards

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/access"
	"app/kanban"
	"app/models"
)

// Store adds a card to the bottom of a column.
func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[kanban.NewCard]()
	if err != nil {
		return web.Fail(err)
	}
	card, err := kanban.AddCard(r, board, form)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(card)
}

// Update edits a card. Send the version you last saw: if someone changed the
// card since, nothing is saved and the response is 422 on "card".
func Update(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	card, err := model.Query[models.Card]().WhereEq("board_id", board.ID).FromRoute(r, "card")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[kanban.EditCard]()
	if err != nil {
		return web.Fail(err)
	}
	updated, err := kanban.UpdateCard(r, card, form)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(updated)
}

// Move puts a card in a column between two others.
func Move(r *web.Request) *web.Response {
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
	moved, err := kanban.MoveCard(r, board, card, form)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(moved)
}

// Destroy deletes a card.
func Destroy(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	card, err := model.Query[models.Card]().WhereEq("board_id", board.ID).FromRoute(r, "card")
	if err != nil {
		return web.Fail(err)
	}
	if err := kanban.DeleteCard(r, card); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
