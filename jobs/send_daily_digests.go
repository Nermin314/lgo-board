package jobs

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

// digestLines caps each board's section; the rest is summed up as "and N more".
const digestLines = 8

// SendDailyDigests emails each user what other people changed yesterday
// (UTC) on the boards they belong to. Users with nothing to report get no
// email. Each email is queued on its own, so one bad address doesn't stop
// the rest.
type SendDailyDigests struct{}

func (SendDailyDigests) Handle(ctx context.Context) error {
	end := date.Now(ctx).UTC().Truncate(24 * time.Hour)
	start := end.Add(-24 * time.Hour)

	entries, err := model.Query[models.Activity]().
		Where("created_at", ">=", start).
		Where("created_at", "<", end).
		With("user").
		OrderBy("id").
		Get(ctx)
	if err != nil || len(entries) == 0 {
		return err
	}
	byBoard := map[int64][]models.Activity{}
	for _, e := range entries {
		byBoard[e.BoardID] = append(byBoard[e.BoardID], e)
	}
	ids := make([]int64, 0, len(byBoard))
	for id := range byBoard {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	members, err := model.Query[models.BoardMember]().WhereIn("board_id", ids).With("user").With("board").OrderBy("board_id").Get(ctx)
	if err != nil {
		return err
	}

	digests := map[int64]*mails.Digest{}
	var order []int64
	for _, m := range members {
		section := mails.DigestBoard{ID: m.BoardID, Name: m.Board.Name}
		for _, e := range byBoard[m.BoardID] {
			if e.UserID == m.UserID {
				continue
			}
			if len(section.Lines) == digestLines {
				section.More++
				continue
			}
			section.Lines = append(section.Lines, e.User.Name+" "+e.Summary)
		}
		if len(section.Lines) == 0 {
			continue
		}
		d, ok := digests[m.UserID]
		if !ok {
			d = &mails.Digest{Name: m.User.Name, Day: start.Format("Monday, January 2")}
			digests[m.UserID] = d
			order = append(order, m.UserID)
		}
		d.Boards = append(d.Boards, section)
	}

	users := map[int64]*models.User{}
	for _, m := range members {
		users[m.UserID] = m.User
	}
	for _, id := range order {
		if err := mail.To(users[id]).Queue(ctx, *digests[id]); err != nil {
			return err
		}
	}

	return nil
}
