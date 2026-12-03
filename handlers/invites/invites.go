// Package invites lets a board's owner invite people by email, and lets the
// invited person accept through the signed link in that email.
package invites

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"app/activity"
	"app/handlers/access"
	"app/models"
	"app/workflows"
)

type InviteForm struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *InviteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleEditor, models.RoleViewer)),
	)
}

// Store invites someone by email and starts the invite's workflow, which
// sends the email and expires the invite if nobody answers.
func Store(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[InviteForm]()
	if err != nil {
		return web.Fail(err)
	}
	if msg, err := refuse(r, board.ID, form.Email); err != nil {
		return web.Fail(err)
	} else if msg != "" {
		return web.Invalid("email", msg)
	}

	invite := models.BoardInvite{
		BoardID:   board.ID,
		Email:     form.Email,
		Role:      form.Role,
		InvitedBy: models.CurrentUser(r).ID,
		Status:    models.InvitePending,
		ExpiresAt: date.Now(r).Add(models.InviteTTL),
	}
	if err := model.Create(r, &invite); err != nil {
		return web.Fail(err)
	}
	id, err := workflow.Attribute("board", fmt.Sprint(board.ID)).Start(r, workflows.InviteMember{InviteID: invite.ID})
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &invite, db.Values{"run_id": id}); err != nil {
		return web.Fail(err)
	}
	activity.Record(r, board.ID, fmt.Sprintf("invited %s as %s", invite.Email, invite.Role))

	return web.Back()
}

// refuse explains why email can't be invited, or returns "".
func refuse(ctx context.Context, boardID int64, email string) (string, error) {
	member, err := model.Query[models.BoardMember]().
		WhereEq("board_id", boardID).
		WhereIn("user_id", db.Table("users").Select("id").WhereEq("email", email)).
		Exists(ctx)
	if err != nil || member {
		return "They're already on this board.", err
	}
	pending, err := model.Query[models.BoardInvite]().
		WhereEq("board_id", boardID).
		WhereEq("email", email).
		WhereEq("status", models.InvitePending).
		Where("expires_at", ">", date.Now(ctx)).
		Exists(ctx)
	if err != nil || pending {
		return "They already have a pending invite.", err
	}

	return "", nil
}

// Destroy revokes a pending invite and cancels its workflow run.
func Destroy(r *web.Request) *web.Response {
	board, _, err := access.Board(r, models.ManageBoard)
	if err != nil {
		return web.Fail(err)
	}
	invite, err := boardInvite(r, board.ID)
	if err != nil {
		return web.Fail(err)
	}
	if invite.Status != models.InvitePending {
		return web.Back()
	}
	if err := model.Update(r, &invite, db.Values{"status": models.InviteRevoked}); err != nil {
		return web.Fail(err)
	}
	if invite.RunID != nil {
		if _, err := workflow.Cancel(r, *invite.RunID, "invite revoked"); err != nil {
			return web.Fail(err)
		}
	}
	activity.Record(r, board.ID, "revoked the invite for "+invite.Email)

	return web.Back()
}

func boardInvite(r *web.Request, boardID int64) (models.BoardInvite, error) {
	id, err := r.PathInt("invite")
	if err != nil {
		return models.BoardInvite{}, &web.Error{Status: http.StatusNotFound}
	}

	return model.Query[models.BoardInvite]().WhereEq("board_id", boardID).WhereEq("id", id).First(r)
}

// Show is the page the email links to (signed). Accepting is a separate POST,
// so a mail scanner that opens the link can't accept on anyone's behalf.
func Show(r *web.Request) *web.Response {
	invite, err := Linked(r)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	_, err = models.MembershipOf(r, invite.BoardID, user.ID)
	member := err == nil
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	state := invite.Status
	if state == models.InvitePending && !invite.Open(date.Now(r)) {
		state = models.InviteExpired
	}

	return inertia.Render("Invites/Show", inertia.Props{
		"invite": inertia.Props{
			"board_id": invite.BoardID,
			"board":    invite.Board.Name,
			"inviter":  invite.Inviter.Name,
			"email":    invite.Email,
			"role":     invite.Role,
			"state":    state,
		},
		"member": member,
	})
}

// Linked loads the invite a signed link names. The signature is checked by
// middleware, and the route requires a signed-in user.
func Linked(r *web.Request) (models.BoardInvite, error) {
	id, err := r.PathInt("invite")
	if err != nil {
		return models.BoardInvite{}, &web.Error{Status: http.StatusNotFound}
	}
	return model.Query[models.BoardInvite]().With("board").With("inviter").WhereEq("id", id).First(r)
}
