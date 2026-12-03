package welcome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// Show is the landing page; signed-in users go straight to their boards.
func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Welcome")
}
