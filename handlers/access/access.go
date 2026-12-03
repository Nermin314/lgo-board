// Package access loads the board a request names and checks the current
// user may act on it.
package access

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Ability builds the permission to check from the user's membership, such as
// models.EditBoard. Nil only requires membership.
type Ability func(models.BoardMember) auth.Ability[models.User]

// Board returns the {board} route model and the user's membership. Boards the
// user isn't a member of are reported as missing (404), not forbidden.
func Board(r *web.Request, ability Ability) (models.Board, models.BoardMember, error) {
	board, err := model.FromRoute[models.Board](r, "board")
	if err != nil {
		return board, models.BoardMember{}, err
	}
	member, err := models.MembershipOf(r, board.ID, models.CurrentUser(r).ID)
	if err != nil {
		return board, member, err
	}
	if ability != nil {
		if err := auth.Authorize(r, ability(member)); err != nil {
			return board, member, err
		}
	}

	return board, member, nil
}
