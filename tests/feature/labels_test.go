package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/laraveltest"
	"go.laravel.com/lottery"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/migrations"
	"app/features"
	"app/models"
	"app/tests"
)

// labelled creates a card on board and returns the path of its labels route.
func labelled(t *testing.T, client *tests.Client, owner *models.User, board models.Board) (models.Card, string) {
	t.Helper()
	addCard(t, client, owner, board, "Write the spec")
	card, err := model.Query[models.Card]().WhereEq("board_id", board.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return card, fmt.Sprintf("/boards/%d/cards/%d/labels", board.ID, card.ID)
}

func TestLabelsAreClosedOnBoardsWithoutTheFlag(t *testing.T) {
	client := tests.New(t)
	feature.Fake(client.Context(), features.CardLabels, false)
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	_, path := labelled(t, client, &owner, board)
	page := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&owner).Get(page).AssertProp("labels", false)
	client.ActingAs(&owner).From(page).Patch(path, url.Values{"labels[]": {"red"}}).AssertBadRequest()
}

func TestEditorsLabelCards(t *testing.T) {
	client := tests.New(t)
	feature.Fake(client.Context(), features.CardLabels, true)
	owner, editor, viewer := client.Create(factories.User), client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &editor, models.RoleEditor)
	tests.Join(t, client, board, &viewer, models.RoleViewer)
	card, path := labelled(t, client, &owner, board)
	page := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&viewer).From(page).Patch(path, url.Values{"labels[]": {"red"}}).AssertForbidden()
	client.ActingAs(&editor).From(page).Patch(path, url.Values{"labels[]": {"pink"}}).AssertInvalid("labels.0")
	client.ActingAs(&editor).From(page).Patch(path, url.Values{"labels[]": {"red", "red"}}).AssertInvalid("labels.1")
	client.ActingAs(&editor).From(page).Patch(path, url.Values{"labels[]": {"red", "blue"}}).AssertRedirectBackWithoutErrors()

	got, err := model.Find[models.Card](client.Context(), card.ID)
	if err != nil || !slices.Equal(got.Labels.V, []string{"red", "blue"}) {
		t.Fatalf("labels = %v, err = %v", got.Labels.V, err)
	}
	client.ActingAs(&viewer).Get(page).AssertProp("labels", true).AssertProp("columns.0.cards.0.labels.1", "blue")
	client.AssertDatabaseHas("activities", db.Values{"board_id": board.ID, "summary": "labelled “Write the spec” red, blue"})

	client.ActingAs(&editor).From(page).Patch(path, url.Values{}).AssertRedirectBackWithoutErrors()
	got, _ = model.Find[models.Card](client.Context(), card.ID)
	if len(got.Labels.V) != 0 {
		t.Fatalf("labels after clearing = %v", got.Labels.V)
	}
}

func TestLabelsRollOutByBoardAndStick(t *testing.T) {
	lucky := tests.New(t, laraveltest.Lottery(lottery.AlwaysWin))
	owner := lucky.Create(factories.User)
	board := tests.BoardOf(t, lucky, &owner)
	lucky.ActingAs(&owner).Get(fmt.Sprintf("/boards/%d", board.ID)).AssertProp("labels", true)

	unlucky := tests.New(t, laraveltest.Lottery(lottery.AlwaysLose))
	owner = unlucky.Create(factories.User)
	board = tests.BoardOf(t, unlucky, &owner)
	unlucky.ActingAs(&owner).Get(fmt.Sprintf("/boards/%d", board.ID)).AssertProp("labels", false)
}

func TestTheOwnerSwitchesLabelsForTheirBoard(t *testing.T) {
	client := tests.New(t, laraveltest.Lottery(lottery.AlwaysLose))
	owner, editor := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	tests.Join(t, client, board, &editor, models.RoleEditor)
	page := fmt.Sprintf("/boards/%d", board.ID)
	other := tests.BoardOf(t, client, &owner)

	client.ActingAs(&editor).From(page).Post(page+"/labels", nil).AssertForbidden()
	client.ActingAs(&owner).From(page).Post(page+"/labels", nil).AssertRedirectBackWithoutErrors()
	client.ActingAs(&editor).Get(page).AssertProp("labels", true)
	client.ActingAs(&owner).Get(fmt.Sprintf("/boards/%d", other.ID)).AssertProp("labels", false)

	client.ActingAs(&owner).From(page).Delete(page + "/labels").AssertRedirectBackWithoutErrors()
	client.ActingAs(&editor).Get(page).AssertProp("labels", false)
}

func TestCardsFromBeforeLabelsStillLoad(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	addCard(t, client, &owner, board, "Older than labels")
	if _, err := db.Table("cards").Update(client.Context(), db.Values{"labels": nil}); err != nil {
		t.Fatal(err)
	}

	backfill := migrations.All[slices.IndexFunc(migrations.All, func(m db.Migration) bool { return m.Name == "2026_12_03_231000_backfill_card_labels" })]
	if err := backfill.Run(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get(fmt.Sprintf("/boards/%d", board.ID)).AssertOK().AssertProp("columns.0.cards.0.title", "Older than labels")
}
