package tests

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/models"
)

// Client and Response name the test client types for helpers.
type (
	Client   = laraveltest.Client
	Response = webtest.Response
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"DATABASE_URL":         "sqlite:storage/database.sqlite",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// BoardOf creates a board owned by owner, with the default columns.
func BoardOf(t testing.TB, client *laraveltest.Client, owner *models.User) models.Board {
	t.Helper()
	board, err := models.NewBoard(client.Context(), owner, "Launch plan")
	if err != nil {
		t.Fatal(err)
	}

	return board
}

// Join adds user to board with role.
func Join(t testing.TB, client *laraveltest.Client, board models.Board, user *models.User, role string) {
	t.Helper()
	m := models.BoardMember{BoardID: board.ID, UserID: user.ID, Role: role}
	if err := model.Create(client.Context(), &m); err != nil {
		t.Fatal(err)
	}
}

// Columns returns the board's columns in order.
func Columns(t testing.TB, client *laraveltest.Client, board models.Board) []models.Column {
	t.Helper()
	cols, err := model.Query[models.Column]().WhereEq("board_id", board.ID).OrderBy("position").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return cols
}

// Cards returns a column's card titles in order.
func Cards(t testing.TB, client *laraveltest.Client, column models.Column) []string {
	t.Helper()
	cards, err := model.Query[models.Card]().WhereEq("column_id", column.ID).OrderBy("position").OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	titles := make([]string, len(cards))
	for i, c := range cards {
		titles[i] = c.Title
	}

	return titles
}
