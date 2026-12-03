package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/features"
	"app/handlers/acceptances"
	"app/handlers/archives"
	"app/handlers/boardlabels"
	"app/handlers/boards"
	"app/handlers/cardlabels"
	"app/handlers/cardmoves"
	"app/handlers/cards"
	"app/handlers/columnmoves"
	"app/handlers/columns"
	"app/handlers/exportfiles"
	"app/handlers/exports"
	"app/handlers/invites"
	"app/handlers/members"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/welcome"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).Name("register.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/boards", boards.Index).Name("dashboard")
		route.Post("/boards", boards.Store).Name("boards.store")
		route.Get("/boards/{board}", boards.Show).Name("boards.show")
		route.Patch("/boards/{board}", boards.Update).Name("boards.update")
		route.Delete("/boards/{board}", boards.Destroy).Name("boards.destroy")
		route.Post("/boards/{board}/archive", archives.Store).Name("boards.archive")
		route.Delete("/boards/{board}/archive", archives.Destroy).Name("boards.restore")

		route.Post("/boards/{board}/columns", columns.Store).Name("columns.store")
		route.Patch("/boards/{board}/columns/{column}", columns.Update).Name("columns.update")
		route.Delete("/boards/{board}/columns/{column}", columns.Destroy).Name("columns.destroy")
		route.Patch("/boards/{board}/columns/{column}/position", columnmoves.Update).Name("columns.move")

		route.Post("/boards/{board}/cards", cards.Store).Name("cards.store")
		route.Patch("/boards/{board}/cards/{card}", cards.Update).Name("cards.update")
		route.Delete("/boards/{board}/cards/{card}", cards.Destroy).Name("cards.destroy")
		route.Patch("/boards/{board}/cards/{card}/position", cardmoves.Update).Name("cards.move")
		route.Middleware(middleware.RequireFeature(features.CardLabels).For(boardScope)).
			Patch("/boards/{board}/cards/{card}/labels", cardlabels.Update).Name("cards.labels")
		route.Post("/boards/{board}/labels", boardlabels.Store).Name("boards.labels.on")
		route.Delete("/boards/{board}/labels", boardlabels.Destroy).Name("boards.labels.off")

		route.Post("/boards/{board}/invites", invites.Store).Name("invites.store")
		route.Delete("/boards/{board}/invites/{invite}", invites.Destroy).Name("invites.destroy")
		route.Delete("/boards/{board}/members/{member}", members.Destroy).Name("members.destroy")
		route.Post("/boards/{board}/exports", exports.Store).Name("exports.store")

		// The emailed link. A guest is sent to log in (or sign up) and comes
		// back here; accepting posts to the same signed URL.
		route.Middleware(middleware.ValidateSignature{}).Group(func(route *routing.Router) {
			route.Get("/invites/{invite}", invites.Show).Name("invites.show")
			route.Post("/invites/{invite}", acceptances.Store).Name("invites.accept")
		})
	})

	// Signed, expiring download links: they work without a session, so API
	// clients can fetch the files too.
	route.Middleware(middleware.ValidateSignature{}).
		Get("/exports/{export}/{format}", exportfiles.Show).Name("exports.download")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// boardScope decides board-scoped feature flags from the {board} route.
func boardScope(r *web.Request) (*models.Board, error) {
	board, err := model.FromRoute[models.Board](r, "board")

	return &board, err
}
