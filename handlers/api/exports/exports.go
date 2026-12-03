// Package exports is the JSON API for board exports: start one, then poll it
// until its files are ready.
package exports

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/boardexport"
	"app/handlers/access"
	"app/models"
)

// Store starts an export of the board (or returns your pending one). The
// files are written in the background; poll the Location to get them.
func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	export, err := boardexport.Request(r, board.ID, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	view, err := boardexport.ViewOf(r, export)
	if err != nil {
		return web.Fail(err)
	}
	location, err := urls.Route(r, "api.exports.show", "board", board.ID, "export", export.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view).WithStatus(http.StatusAccepted).WithHeader("Location", location)
}

// Show reports an export's status. Once it's ready, files holds a signed
// link per format (json, csv) that works for an hour without a token.
func Show(r *web.Request) *web.Response {
	board, _, err := access.Board(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	export, err := model.Query[models.BoardExport]().
		WhereEq("board_id", board.ID).
		WhereEq("requested_by", models.CurrentUser(r).ID).
		FromRoute(r, "export")
	if err != nil {
		return web.Fail(err)
	}
	view, err := boardexport.ViewOf(r, export)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}
