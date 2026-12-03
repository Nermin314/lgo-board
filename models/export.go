package models

import (
	"fmt"
	"time"
)

// Export states.
const (
	ExportPending = "pending"
	ExportReady   = "ready"
	ExportFailed  = "failed"
)

// ExportFiles are the files each export writes, by format.
var ExportFiles = map[string]string{"json": "board.json", "csv": "cards.csv"}

// BoardExport is a JSON + CSV snapshot of a board, written by a queued job
// to the private disk.
type BoardExport struct {
	ID          int64     `json:"id"`
	BoardID     int64     `json:"board_id"`
	RequestedBy int64     `json:"requested_by"`
	Status      string    `json:"status"`
	Cards       int       `json:"cards"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Board *Board `json:"board,omitzero" model:"belongs_to"`
}

// Path is where the export's file of the given format lives on the disk.
func (e BoardExport) Path(format string) string {
	return fmt.Sprintf("exports/%d/%d/%s", e.BoardID, e.ID, ExportFiles[format])
}
