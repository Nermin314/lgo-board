package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/workflow"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
	"app/workflows"
)

// invite posts an invite as owner and returns it with the emailed link.
func invite(t *testing.T, client *tests.Client, sent *mailtest.Fake, owner *models.User, board models.Board, email, role string) (models.BoardInvite, string) {
	t.Helper()
	path := fmt.Sprintf("/boards/%d", board.ID)
	client.ActingAs(owner).From(path).Post(path+"/invites", url.Values{"email": {email}, "role": {role}}).AssertRedirectBackWithoutErrors()

	inv, err := model.Query[models.BoardInvite]().WhereEq("email", strings.ToLower(email)).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	emails := sent.Sent[mails.Invite]()
	if len(emails) == 0 {
		t.Fatal("no invite email was sent")
	}
	return inv, emails[len(emails)-1].Mailable.URL
}

func TestTheOwnerInvitesByEmail(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)

	inv, link := invite(t, client, sent, &owner, board, "Bob@Example.com", models.RoleEditor)

	if inv.Email != "bob@example.com" || inv.Status != models.InvitePending || inv.RunID == nil {
		t.Fatalf("invite = %+v", inv)
	}
	sent.AssertSent(func(m mails.Invite, email *mail.Email) bool {
		return email.HasTo("bob@example.com") && m.Board == "Launch plan" && m.Role == models.RoleEditor
	})
	if want := fmt.Sprintf("/invites/%d?expires=", inv.ID); !strings.Contains(link, want) {
		t.Fatalf("link = %s", link)
	}
	client.AssertDatabaseHas("activities", db.Values{"board_id": board.ID, "summary": "invited bob@example.com as editor"})

	// The owner sees the pending invite; the run waits for an answer.
	client.ActingAs(&owner).Get(fmt.Sprintf("/boards/%d", board.ID)).
		AssertProp("members.invites.0.email", "bob@example.com").
		AssertProp("members.members.0.role", "owner")
	run, _, err := workflow.Find(client.Context(), *inv.RunID)
	if err != nil || run.Status != workflow.Waiting {
		t.Fatalf("run status = %v, err = %v", run.Status, err)
	}
}

func TestInvitesAreChecked(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	owner, editor := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &editor, models.RoleEditor)
	path := fmt.Sprintf("/boards/%d", board.ID)
	post := func(u *models.User, email, role string) *tests.Response {
		return client.ActingAs(u).From(path).Post(path+"/invites", url.Values{"email": {email}, "role": {role}})
	}

	post(&editor, "x@example.com", "editor").AssertForbidden()
	post(&owner, "x@example.com", "owner").AssertInvalid("role")
	post(&owner, "not-an-email", "editor").AssertInvalid("email")
	post(&owner, editor.Email, "viewer").AssertInvalidMessage("email", "They're already on this board.")
	invite(t, client, sent, &owner, board, "x@example.com", "viewer")
	post(&owner, "x@example.com", "editor").AssertInvalidMessage("email", "They already have a pending invite.")

	// Only the owner sees pending invites.
	client.ActingAs(&editor).Get(path).AssertProp("members.members.1.name", editor.Name).AssertPropMissing("members.invites.0")
}

func TestAcceptingAnInvite(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	owner, bob := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	inv, link := invite(t, client, sent, &owner, board, bob.Email, models.RoleViewer)

	client.ActingAs(&bob).Get(link).
		AssertInertia("Invites/Show").
		AssertProp("invite.state", "pending").
		AssertProp("invite.board", "Launch plan").
		AssertProp("member", false)
	client.ActingAs(&bob).From(link).Post(link, nil).AssertRedirect(fmt.Sprintf("/boards/%d", board.ID))

	client.AssertDatabaseHas("board_members", db.Values{"board_id": board.ID, "user_id": bob.ID, "role": models.RoleViewer})
	client.AssertDatabaseHas("board_invites", db.Values{"id": inv.ID, "status": models.InviteAccepted, "accepted_by": bob.ID})
	client.AssertDatabaseHas("activities", db.Values{"board_id": board.ID, "user_id": bob.ID, "summary": "joined the board as viewer"})
	sent.AssertSent(func(m mails.MemberJoined, email *mail.Email) bool {
		return email.HasTo(owner.Email) && m.Member == bob.Name
	})
	run, _, _ := workflow.Find(client.Context(), *inv.RunID)
	if run.Status != workflow.Completed || string(run.Output) != `"accepted"` {
		t.Fatalf("run = %v %s", run.Status, run.Output)
	}

	// The link works once.
	client.ActingAs(&bob).Get(link).AssertProp("invite.state", "accepted").AssertProp("member", true)
	client.ActingAs(&bob).From(link).Post(link, nil).AssertInvalid("invite")
}

func TestAGuestLogsInAndComesBackToTheInvite(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	owner, bob := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	_, link := invite(t, client, sent, &owner, board, bob.Email, models.RoleEditor)

	guest := client.NewBrowser().WithoutRedirects()
	guest.Get(link).AssertRedirect("/login")
	guest.Post("/login", url.Values{"email": {bob.Email}, "password": {"password"}}).AssertRedirectContains(link)
}

func TestATamperedLinkIsRefused(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	owner, bob := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	inv, link := invite(t, client, sent, &owner, board, bob.Email, models.RoleEditor)

	other := strings.Replace(link, fmt.Sprintf("/invites/%d?", inv.ID), fmt.Sprintf("/invites/%d?", inv.ID+1), 1)
	client.ActingAs(&bob).Get(other).AssertForbidden()
	client.ActingAs(&bob).Get(strings.Split(link, "?")[0]).AssertForbidden()
}

func TestAnUnansweredInviteExpiresAfterAWeek(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	owner, bob := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	inv := models.BoardInvite{BoardID: board.ID, Email: bob.Email, Role: models.RoleEditor, InvitedBy: owner.ID, Status: models.InvitePending, ExpiresAt: time.Now().Add(models.InviteTTL)}
	if err := model.Create(client.Context(), &inv); err != nil {
		t.Fatal(err)
	}

	run := workflowtest.Start(client, workflows.InviteMember{InviteID: inv.ID})
	run.AssertStepRan("send invite email").AssertWaitingFor(workflows.AcceptedBy(inv.ID))
	sent.AssertSentTimes[mails.Invite](1)

	client.Travel(models.InviteTTL + time.Minute)
	run.Advance().AssertStepRan("expire invite").AssertCompletedWith(models.InviteExpired)

	client.AssertDatabaseHas("board_invites", db.Values{"id": inv.ID, "status": models.InviteExpired})
	sent.AssertNotSent[mails.MemberJoined]()
}

func TestRevokingAnInviteCancelsItsRun(t *testing.T) {
	client := tests.New(t)
	sent := mailtest.New(client)
	owner, bob := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	inv, link := invite(t, client, sent, &owner, board, bob.Email, models.RoleEditor)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&owner).From(path).Delete(fmt.Sprintf("%s/invites/%d", path, inv.ID)).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseHas("board_invites", db.Values{"id": inv.ID, "status": models.InviteRevoked})
	run, _, _ := workflow.Find(client.Context(), *inv.RunID)
	if run.Status != workflow.Cancelled {
		t.Fatalf("run status = %v", run.Status)
	}
	client.ActingAs(&bob).Get(link).AssertProp("invite.state", "revoked")
	client.ActingAs(&bob).From(link).Post(link, nil).AssertInvalid("invite")
	client.AssertDatabaseMissing("board_members", db.Values{"board_id": board.ID, "user_id": bob.ID})
}

func TestTheOwnerRemovesMembers(t *testing.T) {
	client := tests.New(t)
	owner, editor := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &editor, models.RoleEditor)
	path := fmt.Sprintf("/boards/%d", board.ID)
	ownerM, _ := models.MembershipOf(client.Context(), board.ID, owner.ID)
	editorM, _ := models.MembershipOf(client.Context(), board.ID, editor.ID)

	client.ActingAs(&editor).From(path).Delete(fmt.Sprintf("%s/members/%d", path, ownerM.ID)).AssertForbidden()
	client.ActingAs(&owner).From(path).Delete(fmt.Sprintf("%s/members/%d", path, ownerM.ID)).AssertForbidden()
	client.ActingAs(&owner).From(path).Delete(fmt.Sprintf("%s/members/%d", path, editorM.ID)).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseMissing("board_members", db.Values{"id": editorM.ID})
	client.ActingAs(&editor).Get(path).AssertNotFound()
}
