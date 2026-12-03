// Package boardlabels lets a board's owner switch card labels on or off for
// their board, whatever the rollout decided.
package boardlabels

import (
	"go.laravel.com/feature"
	"go.laravel.com/web"

	"app/activity"
	"app/features"
	"app/handlers/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	if err := feature.For(&board).Activate(r, features.CardLabels); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, "turned on card labels")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	if err := feature.For(&board).Deactivate(r, features.CardLabels); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, "turned off card labels")

	return web.Back()
}
