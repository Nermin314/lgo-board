package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

// BoardChanged tells everyone viewing a board that it changed, so their
// live props reload.
type BoardChanged struct {
	BoardID int64  `json:"board_id"`
	By      string `json:"by"`
	Summary string `json:"summary"`
}

// BoardChannel is the private channel for a board's changes.
func BoardChannel(boardID int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("board.%d", boardID))
}

func (e BoardChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{BoardChannel(e.BoardID)}
}

// BroadcastNow skips the queue: collaborators should see a move at once, and
// Record logs a failed broadcast instead of failing the request.
func (BoardChanged) BroadcastNow() bool { return true }
