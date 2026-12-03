// Package activity records changes to a board and tells everyone else
// viewing it.
package activity

import (
	"log/slog"

	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

// Record logs summary on the board's history and broadcasts BoardChanged to
// the other people viewing it (the sender's tab already has the change).
// The change itself is saved already, so failures here are logged rather than
// failing the request.
func Record(r *web.Request, boardID int64, summary string) {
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
