package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/factory"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/kanban"
	"app/models"
	"app/tests"
)

// apiUser creates a user with a known password and returns them with a fresh
// API token.
func apiUser(t *testing.T, client *tests.Client) (models.User, string) {
	t.Helper()
	pw, err := hash.Make(client.Context(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Password = pw }))
	res := client.PostJSON("/api/tokens", map[string]string{"email": user.Email, "password": "correct horse battery", "name": "test"}).AssertCreated()
	return user, res.JSON[struct {
		Token string `json:"token"`
	}]().Token
}

func TestTokensNeedTheRightPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/tokens", map[string]string{"email": user.Email, "password": "nope", "name": "x"}).
		AssertUnprocessable().AssertInvalid("email")
	client.AssertDatabaseCount("api_tokens", 0)
}

func TestTheAPINeedsAToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/boards").AssertUnauthorized()
	client.WithToken("brd_wrong").GetJSON("/api/boards").AssertUnauthorized()
}

func TestWorkingWithABoardOverTheAPI(t *testing.T) {
	client := tests.New(t)
	_, token := apiUser(t, client)
	api := client.WithToken(token)

	created := api.PostJSON("/api/boards", map[string]string{"name": "API board"}).AssertCreated()
	board := created.JSON[struct {
		ID int64 `json:"id"`
	}]()
	path := fmt.Sprintf("/api/boards/%d", board.ID)
	api.GetJSON("/api/boards").AssertOK().AssertJSONPath("0.name", "API board")
	show := api.GetJSON(path).AssertOK().AssertJSONPath("columns.0.name", "To do").AssertJSONPath("role", "owner")
	full := show.JSON[struct {
		Columns []struct {
			ID int64 `json:"id"`
		} `json:"columns"`
	}]()
	todo, doing := full.Columns[0].ID, full.Columns[1].ID

	card := api.PostJSON(path+"/cards", map[string]any{"column_id": todo, "title": "From a script"}).
		AssertCreated().AssertJSONPath("title", "From a script").AssertJSONPath("version", 1.0)
	c := card.JSON[struct {
		ID int64 `json:"id"`
	}]()
	cardPath := fmt.Sprintf("%s/cards/%d", path, c.ID)

	api.PatchJSON(cardPath, map[string]any{"title": "Edited", "version": 1}).AssertOK().AssertJSONPath("version", 2.0)
	api.PatchJSON(cardPath, map[string]any{"title": "Stale", "version": 1}).AssertUnprocessable().
		AssertInvalidMessage("card", kanban.Conflict)
	api.PatchJSON(cardPath+"/position", map[string]any{"column_id": doing}).AssertOK().AssertJSONPath("column_id", float64(doing))
	api.DeleteJSON(cardPath).AssertNoContent()
	api.GetJSON(cardPath + "/position").AssertStatus(405)
}

func TestTheAPIHidesOtherPeoplesBoards(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	board := tests.BoardOf(t, client, &owner)
	_, token := apiUser(t, client)

	client.WithToken(token).GetJSON(fmt.Sprintf("/api/boards/%d", board.ID)).AssertNotFound()
}

func TestTokenUseIsNotedAtMostOncePerMinute(t *testing.T) {
	client := tests.New(t)
	client.Freeze()
	user, token := apiUser(t, client)
	tests.BoardOf(t, client, &user)
	lastUsed := func() time.Time {
		tok, err := model.Query[models.APIToken]().WhereEq("user_id", user.ID).First(client.Context())
		if err != nil || tok.LastUsedAt == nil {
			t.Fatalf("token = %+v, err = %v", tok, err)
		}
		return *tok.LastUsedAt
	}

	client.WithToken(token).GetJSON("/api/boards").AssertOK()
	first := lastUsed()
	client.Travel(30 * time.Second)
	client.WithToken(token).GetJSON("/api/boards").AssertOK()
	if !lastUsed().Equal(first) {
		t.Fatal("last_used_at was written again within a minute")
	}
	client.Travel(31 * time.Second)
	client.WithToken(token).GetJSON("/api/boards").AssertOK()
	if !lastUsed().After(first) {
		t.Fatal("last_used_at wasn't updated after a minute")
	}
}
