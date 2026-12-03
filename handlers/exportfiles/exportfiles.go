// Package exportfiles serves an export's files through signed links that
// expire, so they work from a browser or a script without a session.
package exportfiles

import (
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
)

var unsafe = regexp.MustCompile(`[^a-z0-9]+`)

func Show(r *web.Request) *web.Response {
	format := r.PathValue("format")
	file, ok := models.ExportFiles[format]
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	id, err := r.PathInt("export")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	export, err := model.Query[models.BoardExport]().With("board").WhereEq("id", id).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if export.Status != models.ExportReady {
		return web.Abort(http.StatusNotFound)
	}
	name := strings.Trim(unsafe.ReplaceAllString(strings.ToLower(export.Board.Name), "-"), "-")
	if name == "" {
		name = "board"
	}

	return web.DiskDownload(storage.From(r), export.Path(format), name+"-"+file)
}
