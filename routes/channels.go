package routes

import (
	"strconv"

	"go.laravel.com/broadcast"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/access"
	"app/models"
)

func Channels(channel *routing.Channels) {
	// board.{id} carries BoardChanged to members; room.{id} tracks who's
	// looking at the board and relays their cursors.
	channel.Private("board.{board}", func(r *web.Request, _ *models.User) (bool, error) {
		_, _, err := access.Board(r, nil)
		return err == nil, err
	})
	channel.Presence("room.{board}", func(r *web.Request, user *models.User) (*broadcast.Member, error) {
		if _, _, err := access.Board(r, nil); err != nil {
			return nil, err
		}

		return &broadcast.Member{
			ID:   strconv.FormatInt(user.ID, 10),
			Info: map[string]any{"id": user.ID, "name": user.Name},
		}, nil
	})
}
