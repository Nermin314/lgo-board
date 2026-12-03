// Package members lets a board's owner remove people from the board.
package members

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/activity"
	"app/handlers/access"
	"app/models"
)

// Destroy removes a member. The owner can't be removed.
func Destroy(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("member")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	member, err := model.Query[models.BoardMember]().With("user").WhereEq("board_id", board.ID).WhereEq("id", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if member.Role == models.RoleOwner {
		return web.Abortf(http.StatusForbidden, "The owner can't be removed.")
	}
	if err := model.Delete(r, &member); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, "removed "+member.User.Name+" from the board")

	return web.Back()
}
