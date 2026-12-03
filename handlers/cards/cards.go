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
	if _, err := kanban.AddCard(r, board, form); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Update changes the fields the request sends, unless the card changed since
// the client loaded it.
func Update(r *web.Request) *web.Response {
	card, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[kanban.EditCard]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := kanban.UpdateCard(r, card, form); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	card, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := kanban.DeleteCard(r, card); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// find returns the {card} on the {board}, for a user who may edit it.
func find(r *web.Request) (models.Card, error) {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return models.Card{}, err
	}

	return model.Query[models.Card]().WhereEq("board_id", board.ID).FromRoute(r, "card")
}
