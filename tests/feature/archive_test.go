package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/workflows"
)

func archivedAt(t *testing.T, client *tests.Client, board models.Board) *time.Time {
	t.Helper()
	b, err := model.Find[models.Board](client.Context(), board.ID)
	if err != nil {
		t.Fatal(err)
	}

	return b.ArchivedAt
}

func TestAnIdleBoardIsArchivedAfterThirtyDays(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)

	run := workflowtest.Start(client, workflows.ArchiveIdleBoard{BoardID: board.ID})
	run.AssertStepRan("check 1").AssertSleeping()

	// A change on day 20 pushes the archive back to day 50.
	client.Travel(20 * 24 * time.Hour)
	note := models.Activity{BoardID: board.ID, UserID: owner.ID, Summary: "added “Spec”"}
	if err := model.Create(client.Context(), &note); err != nil {
		t.Fatal(err)
	}
	client.Travel(11 * 24 * time.Hour)
	run.Advance().AssertStepRan("check 2").AssertSleeping()
	if archivedAt(t, client, board) != nil {
		t.Fatal("archived 11 days after a change")
	}

	client.Travel(20 * 24 * time.Hour)
	run.Advance().AssertStepRan("check 3").AssertCompletedWith("archived")
	if archivedAt(t, client, board) == nil {
		t.Fatal("not archived after 30 idle days")
	}
}

func TestTheWatchStopsForDeletedOrArchivedBoards(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	gone, archived := tests.BoardOf(t, client, &owner), tests.BoardOf(t, client, &owner)
	if err := model.Delete(client.Context(), &gone); err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &archived, db.Values{"archived_at": time.Now()}); err != nil {
		t.Fatal(err)
	}

	workflowtest.Start(client, workflows.ArchiveIdleBoard{BoardID: gone.ID}).AssertCompletedWith("stopped")
	workflowtest.Start(client, workflows.ArchiveIdleBoard{BoardID: archived.ID}).AssertCompletedWith("stopped")
}

func TestCreatingABoardStartsItsIdleWatch(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)
	me := client.Create(factories.User)

	client.ActingAs(&me).From("/boards").Post("/boards", url.Values{"name": {"Roadmap"}}).AssertRedirectContains("/boards/")

	started.AssertStartedTimes[workflows.ArchiveIdleBoard](1)
}

func TestTheOwnerArchivesAndRestores(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)
	owner, editor := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &editor, models.RoleEditor)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&editor).From(path).Post(path+"/archive", nil).AssertForbidden()
	client.ActingAs(&owner).From(path).Post(path+"/archive", nil).AssertRedirectBackWithoutErrors()
	if archivedAt(t, client, board) == nil {
		t.Fatal("not archived")
	}
	client.ActingAs(&owner).Get(path).AssertOK()

	client.ActingAs(&owner).From(path).Delete(path + "/archive").AssertRedirectBackWithoutErrors()
	if archivedAt(t, client, board) != nil {
		t.Fatal("not restored")
	}
	started.AssertStarted(func(w workflows.ArchiveIdleBoard) bool { return w.BoardID == board.ID })
	client.AssertDatabaseHas("activities", db.Values{"board_id": board.ID, "summary": "restored the board"})
}

func TestAnyChangeRestoresAnArchivedBoard(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)
	owner, editor := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &editor, models.RoleEditor)
	if err := model.Update(client.Context(), &board, db.Values{"archived_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	column := tests.Columns(t, client, board)[0]
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&editor).From(path).Post(path+"/cards", url.Values{"column_id": {fmt.Sprint(column.ID)}, "title": {"Back to it"}}).AssertRedirectBackWithoutErrors()

	if archivedAt(t, client, board) != nil {
		t.Fatal("still archived after a change")
	}
	started.AssertStartedTimes[workflows.ArchiveIdleBoard](1)
}

func TestTheWatchIdleCommandCoversOlderBoards(t *testing.T) {
	client := tests.New(t)
	started := workflowtest.New(client)
	owner := client.Create(factories.User)
	tests.BoardOf(t, client, &owner)
	archived := tests.BoardOf(t, client, &owner)
	if err := model.Update(client.Context(), &archived, db.Values{"archived_at": time.Now()}); err != nil {
		t.Fatal(err)
	}

	client.Command("boards:watch-idle").AssertSuccessful().AssertOutputContains("Watching 1 boards.")

	started.AssertStartedTimes[workflows.ArchiveIdleBoard](1)
}
