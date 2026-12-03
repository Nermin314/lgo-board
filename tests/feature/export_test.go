package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/boardexport"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// addCard puts a card in the board's first column through the web routes.
func addCard(t *testing.T, client *tests.Client, owner *models.User, board models.Board, title string) {
	t.Helper()
	column := tests.Columns(t, client, board)[0]
	path := fmt.Sprintf("/boards/%d", board.ID)
	client.ActingAs(owner).From(path).Post(path+"/cards", url.Values{"column_id": {fmt.Sprint(column.ID)}, "title": {title}}).AssertRedirectBackWithoutErrors()
}

func latestExport(t *testing.T, client *tests.Client) models.BoardExport {
	t.Helper()
	e, err := model.Query[models.BoardExport]().OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return e
}

// links are the signed download links the board page and the API show.
func links(t *testing.T, client *tests.Client, export models.BoardExport) map[string]string {
	t.Helper()
	view, err := boardexport.ViewOf(client.Context(), export)
	if err != nil || len(view.Files) != 2 {
		t.Fatalf("view = %+v, err = %v", view, err)
	}

	return view.Files
}

func TestAMemberExportsABoard(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner, viewer := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &viewer, models.RoleViewer)
	addCard(t, client, &owner, board, "Write the spec")
	addCard(t, client, &owner, board, `Say "hi", then go`)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&viewer).From(path).Post(path+"/exports", nil).AssertRedirectBackWithoutErrors()

	export := latestExport(t, client)
	if export.Status != models.ExportReady || export.Cards != 2 || export.RequestedBy != viewer.ID {
		t.Fatalf("export = %+v", export)
	}
	disk := client.Disk("local")
	disk.AssertExists(export.Path("json")).AssertExists(export.Path("csv"))
	client.AssertDatabaseHas("activities", db.Values{"board_id": board.ID, "user_id": viewer.ID, "summary": "exported the board (2 cards)"})

	// The board page lists it with signed links; the CSV link downloads.
	client.ActingAs(&viewer).Get(path).AssertProp("exports.0.status", "ready").AssertProp("exports.0.cards", 2)
	files := links(t, client, export)
	csvFile := client.Get(files["csv"]).AssertOK().AssertDownload("launch-plan-cards.csv").Body
	want := "column,position,title,notes,created_at,updated_at\nTo do,1,Write the spec,"
	if !strings.HasPrefix(csvFile, want) || !strings.Contains(csvFile, `"Say ""hi"", then go"`) {
		t.Fatalf("csv =\n%s", csvFile)
	}
	jsonFile := client.Get(files["json"]).AssertOK().Body
	var snap boardexport.Snapshot
	if err := json.Unmarshal([]byte(jsonFile), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Board.Name != "Launch plan" || len(snap.Columns) != 3 || snap.Columns[0].Cards[0].Title != "Write the spec" {
		t.Fatalf("json = %+v", snap)
	}

	// Others only see their own exports.
	client.ActingAs(&owner).Get(path).AssertPropMissing("exports.0")
}

func TestExportLinksAreSignedAndExpire(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	path := fmt.Sprintf("/boards/%d", board.ID)
	client.ActingAs(&owner).From(path).Post(path+"/exports", nil).AssertRedirectBackWithoutErrors()
	link := links(t, client, latestExport(t, client))["json"]

	client.Get(strings.Split(link, "?")[0]).AssertForbidden()
	client.Get(strings.Replace(link, "/json?", "/csv?", 1)).AssertForbidden()
	client.Travel(boardexport.LinkTTL + time.Minute)
	client.Get(link).AssertForbidden()
}

func TestOutsidersCantExport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner, outsider := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&outsider).From(path).Post(path+"/exports", nil).AssertNotFound()
	client.AssertDatabaseCount("board_exports", 0)
}

func TestAPendingExportIsntStartedTwice(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	queued := queuetest.New(client)
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&owner).From(path).Post(path+"/exports", nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&owner).From(path).Post(path+"/exports", nil).AssertRedirectBackWithoutErrors()

	client.AssertDatabaseCount("board_exports", 1)
	queued.AssertPushedTimes[boardexport.Job](1)
	client.ActingAs(&owner).Get(path).AssertProp("exports.0.status", "pending").AssertPropMissing("exports.0.files")
}

func TestAFailedExportIsMarked(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	export := models.BoardExport{BoardID: board.ID, RequestedBy: owner.ID, Status: models.ExportPending}
	if err := model.Create(client.Context(), &export); err != nil {
		t.Fatal(err)
	}

	if err := (boardexport.Job{ExportID: export.ID}).Failed(client.Context(), fmt.Errorf("disk full")); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseHas("board_exports", db.Values{"id": export.ID, "status": models.ExportFailed})
}

func TestTheAPIStartsAndPollsAnExport(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk())
	user, token := apiUser(t, client)
	other, otherToken := apiUser(t, client)
	board := tests.BoardOf(t, client, &user)
	tests.Join(t, client, board, &other, models.RoleViewer)
	api := client.WithToken(token)

	res := api.PostJSON(fmt.Sprintf("/api/boards/%d/exports", board.ID), nil).AssertAccepted()
	export := latestExport(t, client)
	res.AssertHeaderContains("Location", fmt.Sprintf("/api/boards/%d/exports/%d", board.ID, export.ID))

	show := fmt.Sprintf("/api/boards/%d/exports/%d", board.ID, export.ID)
	api.GetJSON(show).AssertOK().AssertJSONPath("status", "ready").AssertJSONPath("cards", float64(0))
	link := api.GetJSON(show).JSON[boardexport.Export]().Files["csv"]
	client.Get(link).AssertOK().AssertDownload("launch-plan-cards.csv")

	client.WithToken(otherToken).GetJSON(show).AssertNotFound()
	client.WithToken(otherToken).GetJSON(fmt.Sprintf("/api/boards/%d/exports/%d", board.ID+99, export.ID)).AssertNotFound()
}
