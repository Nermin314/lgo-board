package columns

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

type ColumnForm struct {
	Name string `json:"name"`
}

func (f *ColumnForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(60)))
}

// Store adds a column at the right end of the board.
func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ColumnForm]()
	if err != nil {
		return web.Fail(err)
	}
	last, err := model.Query[models.Column]().WhereEq("board_id", board.ID).OrderByDesc("position").First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	column := models.Column{BoardID: board.ID, Name: form.Name, Position: ordering.After(last.Position)}
	if err := model.Create(r, &column); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, "added the column “"+column.Name+"”")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	column, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ColumnForm]()
	if err != nil {
		return web.Fail(err)
	}
	old := column.Name
	if err := model.Update(r, &column, db.Values{"name": form.Name}); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, column.BoardID, "renamed “"+old+"” to “"+column.Name+"”")

	return web.Back()
}

// Destroy deletes the column and its cards.
func Destroy(r *web.Request) *web.Response {
	column, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &column); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, column.BoardID, "deleted the column “"+column.Name+"”")

	return web.Back()
}

// find returns the {column} on the {board}, for a user who may edit it.
func find(r *web.Request) (models.Column, error) {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return models.Column{}, err
	}

	return model.Query[models.Column]().WhereEq("board_id", board.ID).FromRoute(r, "column")
}
