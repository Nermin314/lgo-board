// Package boards is the JSON API for boards.
package boards

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/access"
	"app/kanban"
	"app/models"
	"app/workflows"
)

// NewBoard is the input for creating a board.
type NewBoard struct {
	Name string `json:"name"`
}

func (f *NewBoard) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(80)))
}

// BoardDetail is one board with its columns and cards, in order.
type BoardDetail struct {
	ID      int64           `json:"id"`
	Name    string          `json:"name"`
	Role    string          `json:"role"`
	Columns []models.Column `json:"columns"`
}

// Index lists the boards you belong to.
func Index(r *web.Request) *web.Response {
	boards, err := kanban.BoardsOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(boards)
}

// Store creates a board with the default columns.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewBoard]()
	if err != nil {
		return web.Fail(err)
	}
	board, err := models.NewBoard(r, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}
	if err := workflows.WatchIdle(r, board.ID); err != nil {
		return web.Fail(err)
	}

	return web.Created(board)
}

// Show returns a board with its columns and cards.
func Show(r *web.Request) *web.Response {
	board, member, err := access.Board(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	columns, err := kanban.Columns(r, board.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(BoardDetail{ID: board.ID, Name: board.Name, Role: member.Role, Columns: columns})
}
