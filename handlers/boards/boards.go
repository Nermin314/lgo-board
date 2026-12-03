package boards

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/activity"
	"app/events"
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

// Show renders the board. Its columns and activity are live props: when
// anyone else changes the board, BoardChanged makes every open tab reload
// just those props.
func Show(r *web.Request) *web.Response {
	board, member, err := access.Board(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	changed := events.BoardChanged{BoardID: board.ID}

	return inertia.Render("Boards/Show", inertia.Props{
		"board": inertia.Props{"id": board.ID, "name": board.Name},
		"role":  member.Role,
		"columns": inertia.Lazy(func(ctx context.Context) ([]models.Column, error) {
			return columnsOf(ctx, board.ID)
		}).Live(changed).Throttle(100 * time.Millisecond),
		"activity": inertia.Lazy(func(ctx context.Context) ([]Entry, error) {
			return recent(ctx, board.ID)
		}).Live(changed),
	})
}

// columnsOf returns the board's columns, each with its cards, in order.
func columnsOf(ctx context.Context, boardID int64) ([]models.Column, error) {
	columns, err := model.Query[models.Column]().WhereEq("board_id", boardID).OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	cards, err := model.Query[models.Card]().WhereEq("board_id", boardID).OrderBy("position").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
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

	return columns, nil
}

// Entry is one line of the activity feed.
type Entry struct {
	ID      int64     `json:"id"`
	WhoID   int64     `json:"who_id"`
	Who     string    `json:"who"`
	Summary string    `json:"summary"`
	At      time.Time `json:"at"`
}

func recent(ctx context.Context, boardID int64) ([]Entry, error) {
	rows, err := model.Query[models.Activity]().WhereEq("board_id", boardID).With("user").OrderByDesc("id").Limit(30).Get(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(rows))
	for _, a := range rows {
		entries = append(entries, Entry{ID: a.ID, WhoID: a.UserID, Who: a.User.Name, Summary: a.Summary, At: a.CreatedAt})
	}

	return entries, nil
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
	activity.Record(r, board.ID, "renamed the board to “"+board.Name+"”")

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
