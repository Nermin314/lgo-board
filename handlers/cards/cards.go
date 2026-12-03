package cards

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/activity"
	"app/handlers/access"
	"app/models"
	"app/ordering"
)

// Conflict is the message for an edit made from a stale copy of a card.
const Conflict = "Someone else changed this card. You're now seeing the latest version."

type NewCard struct {
	ColumnID int64  `json:"column_id"`
	Title    string `json:"title"`
}

func (f *NewCard) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ColumnID, rule.Required),
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
	)
}

type EditCard struct {
	Title   validation.Sometimes[string]  `json:"title"`
	Body    validation.Sometimes[*string] `json:"body"`
	Version int64                         `json:"version"`
}

func (f *EditCard) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Max(10_000)),
		rule.Field(&f.Version, rule.Required, rule.Min(1)),
	)
}

// Store adds a card to the bottom of a column.
func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[NewCard]()
	if err != nil {
		return web.Fail(err)
	}
	column, err := model.Query[models.Column]().WhereEq("board_id", board.ID).WhereEq("id", form.ColumnID).First(r)
	if db.IsNotFound(err) {
		return web.Invalid("column_id", "That column isn't on this board.")
	}
	if err != nil {
		return web.Fail(err)
	}
	last, err := model.Query[models.Card]().WhereEq("column_id", form.ColumnID).OrderByDesc("position").First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	card := models.Card{BoardID: board.ID, ColumnID: form.ColumnID, Title: form.Title, Position: ordering.After(last.Position)}
	if err := model.Create(r, &card); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, "added “"+card.Title+"” to "+column.Name)

	return web.Back()
}

// Update changes the fields the request sends, unless the card changed since
// the client loaded it.
func Update(r *web.Request) *web.Response {
	card, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[EditCard]()
	if err != nil {
		return web.Fail(err)
	}
	changed, err := model.Query[models.Card]().
		WhereEq("id", card.ID).
		WhereEq("version", form.Version).
		Update(r, db.Values{"title": form.Title, "body": form.Body, "version": form.Version + 1})
	if err != nil {
		return web.Fail(err)
	}
	if changed == 0 {
		return web.Invalid("card", Conflict)
	}
	title := card.Title
	if t, ok := form.Title.Get(); ok {
		title = t
	}
	activity.Record(r, card.BoardID, "edited “"+title+"”")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	card, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &card); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, card.BoardID, "deleted “"+card.Title+"”")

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
