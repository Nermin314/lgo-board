package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/api/boards"
	"app/handlers/api/cards"
	"app/handlers/api/exports"
	"app/handlers/api/tokens"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Post("/tokens", tokens.Store).Name("api.tokens.store")

	route.Middleware(auth.Via(tokens.User)).Group(func(route *routing.Router) {
		route.Get("/boards", boards.Index).Name("api.boards.index")
		route.Post("/boards", boards.Store).Name("api.boards.store")
		route.Get("/boards/{board}", boards.Show).Name("api.boards.show")

		route.Post("/boards/{board}/cards", cards.Store).Name("api.cards.store")
		route.Patch("/boards/{board}/cards/{card}", cards.Update).Name("api.cards.update")
		route.Patch("/boards/{board}/cards/{card}/position", cards.Move).Name("api.cards.move")
		route.Delete("/boards/{board}/cards/{card}", cards.Destroy).Name("api.cards.destroy")

		route.Post("/boards/{board}/exports", exports.Store).Name("api.exports.store")
		route.Get("/boards/{board}/exports/{export}", exports.Show).Name("api.exports.show")
	})
}
