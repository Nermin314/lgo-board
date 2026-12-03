package boards

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/activity"
	"app/boardexport"
	"app/events"
	"app/features"
	"app/handlers/access"
	"app/kanban"
	"app/models"
	"app/workflows"
)

type BoardForm struct {
	Name string `json:"name"`
}

func (f *BoardForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(80)))
}

// Index lists the boards the user belongs to.
func Index(r *web.Request) *web.Response {
	boards, err := kanban.BoardsOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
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
	if err := workflows.WatchIdle(r, board.ID); err != nil {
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
		"board": inertia.Props{"id": board.ID, "name": board.Name, "archived_at": board.ArchivedAt},
		"role":  member.Role,
		"labels": inertia.Lazy(func(ctx context.Context) (bool, error) {
			return feature.For(&board).Active(ctx, features.CardLabels)
		}).Live(changed),
		"columns": inertia.Lazy(func(ctx context.Context) ([]models.Column, error) {
			return kanban.Columns(ctx, board.ID)
		}).Live(changed).Throttle(100 * time.Millisecond),
		"activity": inertia.Lazy(func(ctx context.Context) ([]Entry, error) {
			return recent(ctx, board.ID)
		}).Live(changed),
		"exports": inertia.Lazy(func(ctx context.Context) ([]boardexport.Export, error) {
			return boardexport.Recent(ctx, board.ID, models.CurrentUser(r).ID)
		}).Live(changed),
		"members": inertia.Lazy(func(ctx context.Context) (People, error) {
			return people(ctx, board.ID, member.Role == models.RoleOwner)
		}).Live(changed),
	})
}

// People are the board's members, and for its owner the pending invites.
type People struct {
	Members []Person  `json:"members"`
	Invites []Pending `json:"invites"`
}

type Person struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Role   string `json:"role"`
}

type Pending struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	ExpiresAt time.Time `json:"expires_at"`
}

func people(ctx context.Context, boardID int64, owner bool) (People, error) {
	rows, err := model.Query[models.BoardMember]().WhereEq("board_id", boardID).With("user").OrderBy("id").Get(ctx)
	if err != nil {
		return People{}, err
	}
	out := People{Members: make([]Person, 0, len(rows)), Invites: []Pending{}}
	for _, m := range rows {
		out.Members = append(out.Members, Person{ID: m.ID, UserID: m.UserID, Name: m.User.Name, Email: m.User.Email, Role: m.Role})
	}
	if !owner {
		return out, nil
	}
	invites, err := model.Query[models.BoardInvite]().
		WhereEq("board_id", boardID).
		WhereEq("status", models.InvitePending).
		Where("expires_at", ">", date.Now(ctx)).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return out, err
	}
	for _, i := range invites {
		out.Invites = append(out.Invites, Pending{ID: i.ID, Email: i.Email, Role: i.Role, ExpiresAt: i.ExpiresAt})
	}

	return out, nil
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
