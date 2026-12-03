package boards

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/access"
	"app/models"
)

type BoardForm struct {
	Name string `json:"name"`
}

func (f *BoardForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(80)))
}

// Summary is a board as the dashboard lists it.
type Summary struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Index lists the boards the user belongs to.
func Index(r *web.Request) *web.Response {
	memberships, err := model.Query[models.BoardMember]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		With("board").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	boards := make([]Summary, 0, len(memberships))
	for _, m := range memberships {
		boards = append(boards, Summary{ID: m.Board.ID, Name: m.Board.Name, Role: m.Role, UpdatedAt: m.Board.UpdatedAt})
	}

	return inertia.Render("Boards/Index", inertia.Props{"boards": boards})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[BoardForm]()
	if err != nil {
		return web.Fail(err)
	}
	board, err := models.NewBoard(r, models.CurrentUser(r), form.Name)
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("boards.show", "board", &board)
}

// Show renders the board with its columns and cards in order.
func Show(r *web.Request) *web.Response {
	board, member, err := access.Board(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	columns, err := model.Query[models.Column]().WhereEq("board_id", board.ID).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	cards, err := model.Query[models.Card]().WhereEq("board_id", board.ID).OrderBy("position").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	byColumn := map[int64][]models.Card{}
	for _, c := range cards {
		byColumn[c.ColumnID] = append(byColumn[c.ColumnID], c)
	}
	for i := range columns {
		columns[i].Cards = byColumn[columns[i].ID]
		if columns[i].Cards == nil {
			columns[i].Cards = []models.Card{}
		}
	}

	return inertia.Render("Boards/Show", inertia.Props{
		"board":   inertia.Props{"id": board.ID, "name": board.Name},
		"role":    member.Role,
		"columns": columns,
	})
}

func Update(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[BoardForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &board, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &board); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
