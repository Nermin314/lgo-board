package feature_test

import (
	"fmt"
	"net/url"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/handlers/cardmoves"
	"app/handlers/cards"
	"app/models"
	"app/ordering"
	"app/tests"
)

func TestAddingCardsAppendsThem(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)
	todo := tests.Columns(t, client, board)[0]
	path := fmt.Sprintf("/boards/%d/cards", board.ID)

	for _, title := range []string{"Write spec", "Build it", "Ship it"} {
		client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).Post(path, url.Values{"column_id": {fmt.Sprint(todo.ID)}, "title": {title}}).AssertRedirectBackWithoutErrors()
	}
	if got := tests.Cards(t, client, todo); !slices.Equal(got, []string{"Write spec", "Build it", "Ship it"}) {
		t.Errorf("cards = %v", got)
	}
	client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).Post(path, url.Values{"column_id": {fmt.Sprint(todo.ID)}, "title": {""}}).AssertInvalid("title")
}

func TestCardsCantGoIntoAnotherBoardsColumn(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	mine := tests.BoardOf(t, client, &me)
	theirs := tests.BoardOf(t, client, new(client.Create(factories.User)))
	foreign := tests.Columns(t, client, theirs)[0]

	client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", mine.ID)).Post(fmt.Sprintf("/boards/%d/cards", mine.ID), url.Values{
		"column_id": {fmt.Sprint(foreign.ID)}, "title": {"Sneaky"},
	}).AssertInvalid("column_id")
	client.AssertDatabaseCount("cards", 0)
}

func card(t *testing.T, client *tests.Client, board models.Board, column models.Column, title string) models.Card {
	t.Helper()
	c := models.Card{BoardID: board.ID, ColumnID: column.ID, Title: title}
	last, _ := model.Query[models.Card]().WhereEq("column_id", column.ID).OrderByDesc("position").First(client.Context())
	c.Position = ordering.After(last.Position)
	if err := model.Create(client.Context(), &c); err != nil {
		t.Fatal(err)
	}

	return c
}

func TestEditingACardChecksItsVersion(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)
	c := card(t, client, board, tests.Columns(t, client, board)[0], "Draft")
	path := fmt.Sprintf("/boards/%d/cards/%d", board.ID, c.ID)

	client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(path, url.Values{"title": {"First edit"}, "version": {"1"}}).AssertRedirectBackWithoutErrors()
	client.AssertDatabaseHas("cards", db.Values{"id": c.ID, "title": "First edit", "version": 2})

	// A second tab still holds version 1.
	client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(path, url.Values{"title": {"Stale edit"}, "version": {"1"}}).
		AssertInvalidMessage("card", cards.Conflict)
	client.AssertDatabaseHas("cards", db.Values{"id": c.ID, "title": "First edit", "version": 2})
}

func TestMovingACardBetweenColumns(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)
	cols := tests.Columns(t, client, board)
	todo, doing := cols[0], cols[1]
	a := card(t, client, board, todo, "A")
	b := card(t, client, board, doing, "B")
	c := card(t, client, board, doing, "C")
	move := func(id int64, form url.Values) *tests.Response {
		return client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(fmt.Sprintf("/boards/%d/cards/%d/position", board.ID, id), form)
	}

	// A goes between B and C.
	move(a.ID, url.Values{"column_id": {fmt.Sprint(doing.ID)}, "prev_id": {fmt.Sprint(b.ID)}, "next_id": {fmt.Sprint(c.ID)}}).
		AssertRedirectBackWithoutErrors()
	if got := tests.Cards(t, client, doing); !slices.Equal(got, []string{"B", "A", "C"}) {
		t.Errorf("doing = %v", got)
	}
	// C goes to the top.
	move(c.ID, url.Values{"column_id": {fmt.Sprint(doing.ID)}, "next_id": {fmt.Sprint(b.ID)}}).AssertRedirectBackWithoutErrors()
	if got := tests.Cards(t, client, doing); !slices.Equal(got, []string{"C", "B", "A"}) {
		t.Errorf("doing = %v", got)
	}
	// B goes back to the empty To do column.
	move(b.ID, url.Values{"column_id": {fmt.Sprint(todo.ID)}}).AssertRedirectBackWithoutErrors()
	if got := tests.Cards(t, client, todo); !slices.Equal(got, []string{"B"}) {
		t.Errorf("todo = %v", got)
	}
}

func TestMovingNextToAStaleNeighbourIsRefused(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)
	cols := tests.Columns(t, client, board)
	a := card(t, client, board, cols[0], "A")
	b := card(t, client, board, cols[1], "B")

	// The client thinks B is in To do, but it's in Doing.
	client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(fmt.Sprintf("/boards/%d/cards/%d/position", board.ID, a.ID), url.Values{
		"column_id": {fmt.Sprint(cols[0].ID)}, "prev_id": {fmt.Sprint(b.ID)},
	}).AssertInvalidMessage("card", cardmoves.Stale)
}

func TestReorderingColumns(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)
	cols := tests.Columns(t, client, board)

	// Done moves to the front.
	client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).Patch(fmt.Sprintf("/boards/%d/columns/%d/position", board.ID, cols[2].ID), url.Values{
		"next_id": {fmt.Sprint(cols[0].ID)},
	}).AssertRedirectBackWithoutErrors()

	var names []string
	for _, c := range tests.Columns(t, client, board) {
		names = append(names, c.Name)
	}
	if !slices.Equal(names, []string{"Done", "To do", "Doing"}) {
		t.Errorf("columns = %v", names)
	}
}
