package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestChangesAreBroadcastToTheBoard(t *testing.T) {
	client := tests.New(t)
	broadcasts := broadcasttest.New(client)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)
	todo := tests.Columns(t, client, board)[0]

	client.ActingAs(&me).From(fmt.Sprintf("/boards/%d", board.ID)).
		Post(fmt.Sprintf("/boards/%d/cards", board.ID), url.Values{"column_id": {fmt.Sprint(todo.ID)}, "title": {"Ship it"}}).
		AssertRedirectBackWithoutErrors()

	broadcasts.AssertBroadcasted(func(e events.BoardChanged, b broadcasttest.Broadcast) bool {
		return b.Channels[0] == events.BoardChannel(board.ID) && e.By == me.Name && strings.Contains(e.Summary, "“Ship it” to To do")
	})
	client.AssertDatabaseHas("activities", db.Values{"board_id": board.ID, "user_id": me.ID, "summary": "added “Ship it” to To do"})
}

func TestTheActivityFeedShowsRecentChanges(t *testing.T) {
	client := tests.New(t)
	me := client.Create(factories.User)
	board := tests.BoardOf(t, client, &me)
	path := fmt.Sprintf("/boards/%d", board.ID)

	client.ActingAs(&me).From(path).Patch(path, url.Values{"name": {"Q1 launch"}})

	client.ActingAs(&me).Get(path).AssertProp("activity.0.summary", "renamed the board to “Q1 launch”").AssertProp("activity.0.who", me.Name)
}

func TestOnlyMembersMaySubscribe(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "test",
		"REVERB_APP_KEY":       "key",
		"REVERB_APP_SECRET":    "secret",
	}))
	owner, outsider := client.Create(factories.User), client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	subscribe := func(u *models.User, channel string) *tests.Response {
		return client.ActingAs(u).Post("/broadcasting/auth", url.Values{"socket_id": {"123.456"}, "channel_name": {channel}})
	}

	subscribe(&owner, fmt.Sprintf("private-board.%d", board.ID)).AssertOK()
	subscribe(&owner, fmt.Sprintf("presence-room.%d", board.ID)).AssertOK().AssertSee(owner.Name)
	subscribe(&outsider, fmt.Sprintf("private-board.%d", board.ID)).AssertForbidden()
	subscribe(&outsider, fmt.Sprintf("presence-room.%d", board.ID)).AssertForbidden()
}
