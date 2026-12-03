// Package activity records changes to a board and tells everyone else
// viewing it.
package activity

import (
	"log/slog"

	"go.laravel.com/broadcast"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	"app/workflows"
)

// Record logs a change to the board (see Note) and counts it as use: an
// archived board is restored and its idle watch starts again.
func Record(r *web.Request, boardID int64, summary string) {
	Note(r, boardID, summary)
	restored, err := db.Table("boards").WhereEq("id", boardID).WhereNotNull("archived_at").Update(r, db.Values{"archived_at": nil})
	if err == nil && restored == 1 {
		err = workflows.WatchIdle(r, boardID)
	}
	if err != nil {
		slog.ErrorContext(r, "activity: restore", "board", boardID, "err", err)
	}
}

// Note logs summary on the board's history and broadcasts BoardChanged to
// the other people viewing it (the sender's tab already has the change).
// The change itself is saved already, so failures here are logged rather than
// failing the request.
func Note(r *web.Request, boardID int64, summary string) {
	user := models.CurrentUser(r)
	entry := models.Activity{BoardID: boardID, UserID: user.ID, Summary: summary}
	if err := model.Create(r, &entry); err != nil {
		slog.ErrorContext(r, "activity: record", "board", boardID, "err", err)
	}
	err := event.Dispatch(broadcast.ToOthers(r), events.BoardChanged{BoardID: boardID, By: user.Name, Summary: summary})
	if err != nil {
		slog.WarnContext(r, "activity: broadcast", "board", boardID, "err", err)
	}
}
