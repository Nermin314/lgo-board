// Package boardexport snapshots a board as JSON and CSV on the private disk.
// A queued job writes the files; signed links that expire serve them.
package boardexport

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/urls"

	"app/events"
	"app/kanban"
	"app/models"
)

// LinkTTL is how long a download link works.
const LinkTTL = time.Hour

// Job writes one export. It lives here so handlers can dispatch it without
// importing the jobs package (which is just the registry).
type Job struct {
	ExportID int64 `json:"export_id"`
}

func (Job) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{5 * time.Second, 30 * time.Second}}
}

func (j Job) Handle(ctx context.Context) error {
	return Write(ctx, j.ExportID)
}

func (j Job) Failed(ctx context.Context, err error) error {
	_, updateErr := db.Table("board_exports").WhereEq("id", j.ExportID).Update(ctx, db.Values{"status": models.ExportFailed})

	return updateErr
}

// Request starts an export of board for user, unless one of theirs is still
// pending, which it returns instead.
func Request(ctx context.Context, boardID, userID int64) (models.BoardExport, error) {
	pending, err := model.Query[models.BoardExport]().
		WhereEq("board_id", boardID).
		WhereEq("requested_by", userID).
		WhereEq("status", models.ExportPending).
		First(ctx)
	if err == nil || !db.IsNotFound(err) {
		return pending, err
	}
	export := models.BoardExport{BoardID: boardID, RequestedBy: userID, Status: models.ExportPending}
	if err := model.Create(ctx, &export); err != nil {
		return export, err
	}
	_, err = queue.Dispatch(ctx, Job{ExportID: export.ID})

	return export, err
}

// Snapshot is the JSON file's shape.
type Snapshot struct {
	Board      SnapshotBoard    `json:"board"`
	ExportedAt time.Time        `json:"exported_at"`
	Columns    []SnapshotColumn `json:"columns"`
}

type SnapshotBoard struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type SnapshotColumn struct {
	Name  string         `json:"name"`
	Cards []SnapshotCard `json:"cards"`
}

type SnapshotCard struct {
	Title     string    `json:"title"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Write builds the export's files, marks it ready and tells the board.
func Write(ctx context.Context, exportID int64) error {
	export, err := model.Query[models.BoardExport]().With("board").WhereEq("id", exportID).First(ctx)
	if err != nil {
		return err
	}
	columns, err := kanban.Columns(ctx, export.BoardID)
	if err != nil {
		return err
	}

	snap := Snapshot{Board: SnapshotBoard{ID: export.Board.ID, Name: export.Board.Name}, ExportedAt: date.Now(ctx).UTC(), Columns: []SnapshotColumn{}}
	var table strings.Builder
	w := csv.NewWriter(&table)
	_ = w.Write([]string{"column", "position", "title", "notes", "created_at", "updated_at"})
	cards := 0
	for _, col := range columns {
		sc := SnapshotColumn{Name: col.Name, Cards: []SnapshotCard{}}
		for i, card := range col.Cards {
			notes := ""
			if card.Body != nil {
				notes = *card.Body
			}
			sc.Cards = append(sc.Cards, SnapshotCard{Title: card.Title, Notes: notes, CreatedAt: card.CreatedAt.UTC(), UpdatedAt: card.UpdatedAt.UTC()})
			_ = w.Write([]string{col.Name, fmt.Sprint(i + 1), card.Title, notes, card.CreatedAt.UTC().Format(time.RFC3339), card.UpdatedAt.UTC().Format(time.RFC3339)})
			cards++
		}
		snap.Columns = append(snap.Columns, sc)
	}
	w.Flush()
	body, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	if err := storage.Put(ctx, export.Path("json"), body); err != nil {
		return err
	}
	if err := storage.Put(ctx, export.Path("csv"), []byte(table.String())); err != nil {
		return err
	}
	if err := model.Update(ctx, &export, db.Values{"status": models.ExportReady, "cards": cards}); err != nil {
		return err
	}

	user, err := model.Find[models.User](ctx, export.RequestedBy)
	if err != nil {
		return err
	}
	summary := fmt.Sprintf("exported the board (%d cards)", cards)
	entry := models.Activity{BoardID: export.BoardID, UserID: user.ID, Summary: summary}
	if err := model.Create(ctx, &entry); err != nil {
		return err
	}
	// Everyone, the requester included: their tab shows the download links.
	if err := event.Dispatch(ctx, events.BoardChanged{BoardID: export.BoardID, By: user.Name, Summary: summary}); err != nil {
		slog.WarnContext(ctx, "boardexport: broadcast", "board", export.BoardID, "err", err)
	}

	return nil
}

// Export is an export as clients see it. Files holds signed download links,
// valid for LinkTTL, once the export is ready.
type Export struct {
	ID        int64             `json:"id"`
	Status    string            `json:"status"`
	Cards     int               `json:"cards"`
	CreatedAt time.Time         `json:"created_at"`
	Files     map[string]string `json:"files,omitempty"`
}

func ViewOf(ctx context.Context, e models.BoardExport) (Export, error) {
	v := Export{ID: e.ID, Status: e.Status, Cards: e.Cards, CreatedAt: e.CreatedAt}
	if e.Status != models.ExportReady {
		return v, nil
	}
	v.Files = map[string]string{}
	for format := range models.ExportFiles {
		link, err := urls.TemporarySignedRoute(ctx, "exports.download", LinkTTL, "export", e.ID, "format", format)
		if err != nil {
			return v, err
		}
		v.Files[format] = link
	}

	return v, nil
}

// Recent lists user's last exports of a board, newest first.
func Recent(ctx context.Context, boardID, userID int64) ([]Export, error) {
	rows, err := model.Query[models.BoardExport]().WhereEq("board_id", boardID).WhereEq("requested_by", userID).OrderByDesc("id").Limit(5).Get(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]Export, 0, len(rows))
	for _, e := range rows {
		v, err := ViewOf(ctx, e)
		if err != nil {
			return nil, err
		}
		views = append(views, v)
	}

	return views, nil
}
