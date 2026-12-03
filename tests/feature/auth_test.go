package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/hash"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/boards").AssertRedirectToRoute("login")
}

func TestSigningUpCreatesAFirstBoard(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ada Lovelace"},
		"email":                 {"Ada@Example.com"},
		"password":              {"correct horse battery"},
		"password_confirmation": {"correct horse battery"},
	}).AssertRedirectContains("/boards/")

	client.AssertDatabaseHas("users", db.Values{"email": "ada@example.com"})
	client.AssertDatabaseHas("boards", db.Values{"name": "My first board"})
	client.AssertDatabaseCount("columns", 3)
	client.Get("/boards").AssertOK().AssertInertia("Boards/Index").AssertProp("boards.0.role", "owner")
}

func TestSignUpNeedsAConfirmedPassword(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name": {"Ada"}, "email": {"ada@example.com"},
		"password": {"correct horse battery"}, "password_confirmation": {"something else"},
	}).AssertInvalid("password")
	client.AssertDatabaseCount("users", 0)
}

func TestLoggingInAndOut(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Password = password }))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"correct horse battery"}}).
		AssertRedirectToRoute("dashboard")
	client.Get("/boards").AssertOK()
	client.Post("/logout", nil).AssertRedirect("/")
	client.Get("/boards").AssertRedirectToRoute("login")
}

func TestLoginIsThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}})
	}
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalidMessage("email", "Too many login attempts. Please try again in a minute.")
}
