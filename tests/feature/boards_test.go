package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheDashboardListsOnlyMyBoards(t *testing.T) {
	client := tests.New(t)
	me, other := client.Create(factories.User), client.Create(factories.User)
	tests.BoardOf(t, client, &me)
	tests.BoardOf(t, client, &other)

	client.ActingAs(&me).Get("/boards").AssertInertia("Boards/Index").AssertProp("boards.0.name", "Launch plan").AssertPropMissing("boards.1")
}

func TestCreatingABoard(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)

	client.ActingAs(&me).From("/boards").Post("/boards", url.Values{"name": {""}}).AssertInvalid("name")
	client.ActingAs(&me).From("/boards").Post("/boards", url.Values{"name": {"Roadmap"}}).AssertRedirectContains("/boards/")

	client.AssertDatabaseHas("boards", db.Values{"name": "Roadmap", "owner_id": me.ID})
	client.AssertDatabaseHas("board_members", db.Values{"user_id": me.ID, "role": models.RoleOwner})
}

func TestTheBoardShowsColumnsInOrder(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)

	client.ActingAs(&me).Get(fmt.Sprintf("/boards/%d", board.ID)).
		AssertInertia("Boards/Show").
		AssertProp("role", "owner").
		AssertProp("columns.0.name", "To do").
		AssertProp("columns.2.name", "Done")
}

func TestOutsidersGetNotFound(t *testing.T) {
	client := tests.New(t)
	owner, outsider := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&outsider).Get(path).AssertNotFound()
	client.ActingAs(&outsider).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(path, url.Values{"name": {"Mine now"}}).AssertNotFound()
	client.ActingAs(&outsider).From(fmt.Sprintf("/boards/%d", board.ID)).Post(path+"/columns", url.Values{"name": {"x"}}).AssertNotFound()
}

func TestViewersCanLookButNotTouch(t *testing.T) {
	client := tests.New(t)
	owner, viewer := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &viewer, models.RoleViewer)
	column := tests.Columns(t, client, board)[0]
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&viewer).Get(path).AssertOK().AssertProp("role", "viewer")
	client.ActingAs(&viewer).From(fmt.Sprintf("/boards/%d", board.ID)).Post(path+"/cards", url.Values{"column_id": {fmt.Sprint(column.ID)}, "title": {"x"}}).AssertForbidden()
	client.ActingAs(&viewer).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(path, url.Values{"name": {"x"}}).AssertForbidden()
}

func TestOnlyTheOwnerRenamesAndDeletes(t *testing.T) {
	client := tests.New(t)
	owner, editor := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &editor, models.RoleEditor)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&editor).From(fmt.Sprintf("/boards/%d", board.ID)).Delete(path).AssertForbidden()
	client.ActingAs(&owner).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(path, url.Values{"name": {"Renamed"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("boards", db.Values{"id": board.ID, "name": "Renamed"})
	client.ActingAs(&owner).From(fmt.Sprintf("/boards/%d", board.ID)).Delete(path).AssertRedirectToRoute("dashboard")
	client.AssertDatabaseMissing("boards", db.Values{"id": board.ID})
	client.AssertDatabaseCount("columns", 0)
}
