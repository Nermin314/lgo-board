package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/model"

	"app/ordering"
)

// Board roles, from most to least access.
const (
	RoleOwner  = "owner"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

type Board struct {
	ID         int64      `json:"id"`
	OwnerID    int64      `json:"owner_id"`
	Name       string     `json:"name"`
	ArchivedAt *time.Time `json:"archived_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Columns []Column      `json:"columns,omitzero" model:"has_many"`
	Members []BoardMember `json:"members,omitzero" model:"has_many"`
}

// BoardMember gives a user a role on a board.
type BoardMember struct {
	ID        int64     `json:"id"`
	BoardID   int64     `json:"board_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User  *User  `json:"user,omitzero" model:"belongs_to"`
	Board *Board `json:"board,omitzero" model:"belongs_to"`
}

// FeatureScope lets feature flags be decided per board, so everyone on a
// board sees the same thing.
func (b *Board) FeatureScope() string {
	return feature.KeyOf("Board", b.ID)
}

// DefaultColumns start every new board.
var DefaultColumns = []string{"To do", "Doing", "Done"}

// NewBoard creates a board owned by owner, with the default columns.
func NewBoard(ctx context.Context, owner *User, name string) (Board, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (Board, error) {
		board := Board{OwnerID: owner.ID, Name: name}
		if err := model.Create(ctx, &board); err != nil {
			return board, err
		}
		member := BoardMember{BoardID: board.ID, UserID: owner.ID, Role: RoleOwner}
		if err := model.Create(ctx, &member); err != nil {
			return board, err
		}
		position := ""
		for _, name := range DefaultColumns {
			position = ordering.After(position)
			column := Column{BoardID: board.ID, Name: name, Position: position}
			if err := model.Create(ctx, &column); err != nil {
				return board, err
			}
		}

		return board, nil
	})
}

// MembershipOf returns the user's membership of a board. It fails with a
// not-found error for non-members, so handlers answer 404 and don't reveal
// that the board exists.
func MembershipOf(ctx context.Context, boardID, userID int64) (BoardMember, error) {
	return model.Query[BoardMember]().WhereEq("board_id", boardID).WhereEq("user_id", userID).First(ctx)
}

// EditBoard allows changing the board's columns and cards.
func EditBoard(m BoardMember) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(m.UserID == user.ID && (m.Role == RoleOwner || m.Role == RoleEditor))
	}
}

// ManageBoard allows renaming and deleting the board.
func ManageBoard(m BoardMember) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(m.UserID == user.ID && m.Role == RoleOwner)
	}
}
