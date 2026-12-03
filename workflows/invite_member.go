package workflows

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/workflow"

	"app/mails"
	"app/models"
)

// InviteMember emails an invite, then waits for it to be accepted. The accept
// route adds the member itself (so the new member lands on the board at once)
// and resumes this run with their user ID; the run then tells the inviter.
// Without an answer within models.InviteTTL the invite expires.
type InviteMember struct {
	InviteID int64 `json:"invite_id"`
}

func (InviteMember) WorkflowName() string {
	return "boards.invite"
}

// AcceptedBy is resumed with the ID of the user who accepted the invite.
func AcceptedBy(inviteID int64) workflow.Token[int64] {
	return workflow.Token[int64](fmt.Sprintf("invites.%d.accepted", inviteID))
}

func (w InviteMember) Handle(run *workflow.Run) (string, error) {
	if err := run.Do("send invite email", w.sendInvite); err != nil {
		return "", err
	}
	userID, accepted, err := run.WaitWithin(AcceptedBy(w.InviteID), models.InviteTTL)
	if err != nil {
		return "", err
	}
	if !accepted {
		return models.InviteExpired, run.Do("expire invite", w.expire)
	}

	return models.InviteAccepted, run.Do("tell the inviter", w.tellInviter(userID))
}

func (w InviteMember) invite(ctx context.Context) (models.BoardInvite, error) {
	return model.Query[models.BoardInvite]().With("board").With("inviter").WhereEq("id", w.InviteID).First(ctx)
}

func (w InviteMember) sendInvite(ctx context.Context) error {
	invite, err := w.invite(ctx)
	if err != nil {
		return err
	}
	if invite.Status != models.InvitePending {
		return nil // revoked before the email went out
	}
	link, err := urls.TemporarySignedRouteUntil(ctx, "invites.show", invite.ExpiresAt, "invite", invite.ID)
	if err != nil {
		return err
	}

	return mail.To(mail.Addr(invite.Email)).Send(ctx, mails.Invite{
		Inviter: invite.Inviter.Name,
		Board:   invite.Board.Name,
		Role:    invite.Role,
		URL:     link,
		Days:    int(models.InviteTTL.Hours() / 24),
	})
}

// expire marks the invite expired unless it was answered meanwhile.
func (w InviteMember) expire(ctx context.Context) error {
	_, err := db.Table("board_invites").
		WhereEq("id", w.InviteID).
		WhereEq("status", models.InvitePending).
		Update(ctx, db.Values{"status": models.InviteExpired})

	return err
}

func (w InviteMember) tellInviter(userID int64) func(context.Context) error {
	return func(ctx context.Context) error {
		invite, err := w.invite(ctx)
		if err != nil {
			return err
		}
		member, err := model.Find[models.User](ctx, userID)
		if err != nil {
			return err
		}

		return mail.To(invite.Inviter).Send(ctx, mails.MemberJoined{
			Member:  member.Name,
			Board:   invite.Board.Name,
			BoardID: invite.BoardID,
			Role:    invite.Role,
		})
	}
}
