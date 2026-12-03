package models

import (
	"time"

	"go.laravel.com/db"
)

type Card struct {
	ID       int64   `json:"id"`
	BoardID  int64   `json:"board_id"`
	ColumnID int64   `json:"column_id"`
	Title    string  `json:"title"`
	Body     *string `json:"body"`
	Position string  `json:"position"`
	// Version goes up on every change, so an edit made from a stale copy is
	// refused instead of silently overwriting someone else's.
	Version int64 `json:"version" db:",default"`
	// Labels are colours from features.Labels, shown on boards that have
	// the card-labels feature.
	Labels    db.JSON[[]string] `json:"labels"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}
