// Package acceptances accepts a board invite through its signed link.
package acceptances

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/activity"
	"app/handlers/invites"
	"app/models"
	"app/workflows"
)

// Store adds the signed-in user to the board and resumes the invite's run
// (which tells the inviter). The status update only succeeds while the invite
// is pending and unexpired, so a link can be used once.
func Store(r *web.Request) *web.Response {
	invite, err := invites.Linked(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		taken, err := db.Table("board_invites").
			WhereEq("id", invite.ID).
			WhereEq("status", models.InvitePending).
			Where("expires_at", ">", date.Now(ctx)).
			Update(ctx, db.Values{"status": models.InviteAccepted, "accepted_by": user.ID})
		if err != nil {
			return err
		}
		if taken == 0 {
			return &web.InputError{Fields: validation.Errors{{Field: "invite", Messages: []string{"This invite is no longer valid."}}}}
		}
		_, err = models.MembershipOf(ctx, invite.BoardID, user.ID)
		if db.IsNotFound(err) {
			m := models.BoardMember{BoardID: invite.BoardID, UserID: user.ID, Role: invite.Role}
			err = model.Create(ctx, &m)
		}
		if err != nil {
			return err
		}
		_, err = workflow.Resume(ctx, workflows.AcceptedBy(invite.ID), user.ID)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	activity.Record(r, invite.BoardID, "joined the board as "+invite.Role)

	return web.RedirectRoute("boards.show", "board", invite.BoardID)
}
