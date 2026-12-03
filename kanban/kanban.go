// Package kanban holds the board's card operations, shared by the web pages
// and the JSON API. Input errors come back as *web.InputError, which
// web.Fail turns into "back to the form" for pages and a 422 for the API.
package kanban

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/activity"
	"app/models"
	"app/ordering"
)

// Conflict is the message for an edit made from a stale copy of a card.
const Conflict = "Someone else changed this card. You're now seeing the latest version."

// Stale is the message when the neighbours a move was based on have moved.
const Stale = "The board changed while you were dragging. It's been refreshed."

// NewCard is the input for adding a card to the bottom of a column.
type NewCard struct {
	// ColumnID is the column the card goes in.
	ColumnID int64 `json:"column_id"`
	// Title is the card's one-line summary.
	Title string `json:"title"`
}

func (f *NewCard) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ColumnID, rule.Required),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
	)
}

// EditCard changes a card; fields left out stay as they are.
type EditCard struct {
	Title validation.Sometimes[string]  `json:"title"`
	Body  validation.Sometimes[*string] `json:"body"`
	// Version is the version the client last saw. The edit is refused if
	// someone changed the card since.
	Version int64 `json:"version"`
}

func (f *EditCard) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Max(10_000)),
		rule.Field(&f.Version, rule.Required, rule.Min(1)),
	)
}

// Move places a card in ColumnID between the cards PrevID (above) and
// NextID (below); leave either out at the ends of the column.
type Move struct {
	ColumnID int64  `json:"column_id"`
	PrevID   *int64 `json:"prev_id"`
	NextID   *int64 `json:"next_id"`
}

func (f *Move) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ColumnID, rule.Required))
}

func invalid(field, message string) error {
	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{message}}}}
}

// column returns the board's column id, or an input error on field.
func column(ctx context.Context, boardID, id int64, field string) (models.Column, error) {
	c, err := model.Query[models.Column]().WhereEq("board_id", boardID).WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return c, invalid(field, "That column isn't on this board.")
	}

	return c, err
}

// AddCard appends a card to a column of the board.
func AddCard(r *web.Request, board models.Board, form NewCard) (models.Card, error) {
	col, err := column(r, board.ID, form.ColumnID, "column_id")
	if err != nil {
		return models.Card{}, err
	}
	last, err := model.Query[models.Card]().WhereEq("column_id", col.ID).OrderByDesc("position").First(r)
	if err != nil && !db.IsNotFound(err) {
		return models.Card{}, err
	}
	card := models.Card{BoardID: board.ID, ColumnID: col.ID, Title: form.Title, Position: ordering.After(last.Position)}
	if err := model.Create(r, &card); err != nil {
		return card, err
	}
	activity.Record(r, board.ID, "added “"+card.Title+"” to "+col.Name)

	return model.Find[models.Card](r, card.ID)
}

// UpdateCard applies form to card if nobody changed it since form.Version.
func UpdateCard(r *web.Request, card models.Card, form EditCard) (models.Card, error) {
	changed, err := model.Query[models.Card]().
		WhereEq("id", card.ID).
		WhereEq("version", form.Version).
		Update(r, db.Values{"title": form.Title, "body": form.Body, "version": form.Version + 1})
	if err != nil {
		return card, err
	}
	if changed == 0 {
		return card, invalid("card", Conflict)
	}
	updated, err := model.Find[models.Card](r, card.ID)
	if err != nil {
		return card, err
	}
	activity.Record(r, card.BoardID, "edited “"+updated.Title+"”")

	return updated, nil
}

// MoveCard moves card as form says. Moves don't check the card's version:
// if two people drag the same card, the last drop wins, which is harmless.
func MoveCard(r *web.Request, board models.Board, card models.Card, form Move) (models.Card, error) {
	col, err := column(r, board.ID, form.ColumnID, "column_id")
	if err != nil {
		return card, err
	}
	lo, err := neighbour(r, col.ID, card.ID, form.PrevID)
	if err != nil {
		return card, err
	}
	hi, err := neighbour(r, col.ID, card.ID, form.NextID)
	if err != nil {
		return card, err
	}
	position, err := ordering.Between(lo, hi)
	if err != nil {
		return card, invalid("card", Stale)
	}
	if err := model.Update(r, &card, db.Values{"column_id": col.ID, "position": position}); err != nil {
		return card, err
	}
	activity.Record(r, board.ID, "moved “"+card.Title+"” to "+col.Name)

	return card, nil
}

// neighbour returns the position of card id in the column, or "" for none.
func neighbour(ctx context.Context, columnID, moving int64, id *int64) (string, error) {
	if id == nil {
		return "", nil
	}
	if *id == moving {
		return "", invalid("card", Stale)
	}
	c, err := model.Query[models.Card]().WhereEq("column_id", columnID).WhereEq("id", *id).First(ctx)
	if db.IsNotFound(err) {
		return "", invalid("card", Stale)
	}

	return c.Position, err
}

// DeleteCard deletes card.
func DeleteCard(r *web.Request, card models.Card) error {
	if err := model.Delete(r, &card); err != nil {
		return err
	}
	activity.Record(r, card.BoardID, "deleted “"+card.Title+"”")

	return nil
}

// Columns returns the board's columns, each with its cards, in order.
func Columns(ctx context.Context, boardID int64) ([]models.Column, error) {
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

// Summary is a board as a list shows it.
type Summary struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	UpdatedAt time.Time `json:"updated_at"`
	// ArchivedAt is set once the board sat idle for 30 days (or its owner
	// archived it). Any change to the board clears it.
	ArchivedAt *time.Time `json:"archived_at"`
}

// BoardsOf lists the boards user belongs to, newest membership first.
func BoardsOf(ctx context.Context, user *models.User) ([]Summary, error) {
	memberships, err := model.Query[models.BoardMember]().WhereEq("user_id", user.ID).With("board").OrderByDesc("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	boards := make([]Summary, 0, len(memberships))
	for _, m := range memberships {
		boards = append(boards, Summary{ID: m.Board.ID, Name: m.Board.Name, Role: m.Role, UpdatedAt: m.Board.UpdatedAt, ArchivedAt: m.Board.ArchivedAt})
	}

	return boards, nil
}
