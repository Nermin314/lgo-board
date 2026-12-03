package models

import "time"

// Activity is one line of a board's history, such as "moved “Spec” to Done".
type Activity struct {
	ID        int64     `json:"id"`
	BoardID   int64     `json:"board_id"`
	UserID    int64     `json:"user_id"`
	Summary   string    `json:"summary"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

// TableName keeps the plural readable.
func (Activity) TableName() string { return "activities" }
