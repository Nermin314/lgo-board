// Package cardlabels sets the coloured labels on a card. The route is only
// open on boards that have the card-labels feature.
package cardlabels

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/activity"
	"app/features"
	"app/handlers/access"
	"app/models"
)

type LabelsForm struct {
	Labels []string `json:"labels"`
}

func (f *LabelsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Labels, rule.Max(len(features.Labels)), rule.Each(rule.In(features.Labels...), rule.Distinct)))
}

func Update(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.EditBoard)
	if err != nil {
		return web.Fail(err)
	}
	card, err := model.Query[models.Card]().WhereEq("board_id", board.ID).FromRoute(r, "card")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[LabelsForm]()
	if err != nil {
		return web.Fail(err)
	}
	labels := form.Labels
	if labels == nil {
		labels = []string{}
	}
	if err := model.Update(r, &card, db.Values{"labels": db.JSON[[]string]{V: labels}}); err != nil {
		return web.Fail(err)
	}
	summary := "cleared the labels on “" + card.Title + "”"
	if len(labels) > 0 {
		summary = "labelled “" + card.Title + "” " + strings.Join(labels, ", ")
	}
	activity.Record(r, board.ID, summary)

	return web.Back()
}
