// Package archives lets a board's owner archive a board or restore it.
package archives

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/activity"
	"app/handlers/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	if board.ArchivedAt != nil {
		return web.Back()
	}
	if err := model.Update(r, &board, db.Values{"archived_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}
	activity.Note(r, board.ID, "archived the board")

	return web.Back()
}

// Destroy restores an archived board. Recording the change does the work:
// any change clears archived_at and restarts the idle watch.
func Destroy(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	if board.ArchivedAt != nil {
		activity.Record(r, board.ID, "restored the board")
	}

	return web.Back()
}
