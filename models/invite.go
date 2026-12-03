package models

import (
	"time"

	"go.laravel.com/workflow"
)

// Invite states. Only pending invites can be accepted or revoked.
const (
	InvitePending  = "pending"
	InviteAccepted = "accepted"
	InviteExpired  = "expired"
	InviteRevoked  = "revoked"
)

// InviteTTL is how long an invite link works.
const InviteTTL = 7 * 24 * time.Hour

// BoardInvite asks someone, by email, to join a board with a role. The
// invite's workflow run (RunID) sends the email and expires it after
// InviteTTL; accepting happens through a signed link.
type BoardInvite struct {
	ID         int64           `json:"id"`
	BoardID    int64           `json:"board_id"`
	Email      string          `json:"email"`
	Role       string          `json:"role"`
	InvitedBy  int64           `json:"invited_by"`
	Status     string          `json:"status"`
	AcceptedBy *int64          `json:"accepted_by"`
	RunID      *workflow.RunID `json:"-"`
	ExpiresAt  time.Time       `json:"expires_at"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`

	Board   *Board `json:"board,omitzero" model:"belongs_to"`
	Inviter *User  `json:"inviter,omitzero" model:"belongs_to,foreign_key=invited_by"`
}

// Open reports whether the invite can still be accepted at now.
func (i BoardInvite) Open(now time.Time) bool {
	return i.Status == InvitePending && now.Before(i.ExpiresAt)
}
