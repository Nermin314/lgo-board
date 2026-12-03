// Package exports lets any member of a board ask for a JSON + CSV export.
package exports

import (
	"go.laravel.com/web"

	"app/boardexport"
	"app/handlers/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := boardexport.Request(r, board.ID, models.CurrentUser(r).ID); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
