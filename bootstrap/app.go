package bootstrap

import (
	"context"
	"encoding/json"
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	openapi "github.com/Nermin314/lgo-openapi"
	"html/template"
	"net/url"
	"strconv"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/docs"
	"app/features"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/workflows"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{openapi.New(openapi.Options{Spec: docs.OpenAPI, Public: true})},
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// A reverse proxy on the same machine (tailscale serve, Caddy)
			// terminates TLS; trust its X-Forwarded-* so URLs stay https.
			m.Proxies = []string{"127.0.0.1/32", "::1/128"}
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views:     resources.Views,
		ViewFuncs: viewFuncs,

		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,
		Features:  features.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var user any
	if u := models.CurrentUser(r); u != nil {
		user = inertia.Props{"id": u.ID, "name": u.Name, "email": u.Email}
	}

	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
		"auth":   inertia.Props{"user": user},
	}, nil
}

// viewFuncs gives the root view {{reverbClient}}: the browser's Echo settings,
// read at runtime so one built binary works on any host.
func viewFuncs(ctx context.Context) template.FuncMap {
	return template.FuncMap{
		"reverbClient": func() template.JS {
			cfg := config.From(ctx).Broadcasting
			conn, ok := cfg.Connections["reverb"]
			if cfg.Connection != "reverb" || !ok || conn.Key == "" {
				return "null"
			}
			u, err := url.Parse(conn.URL)
			if err != nil {
				return "null"
			}
			port, _ := strconv.Atoi(u.Port())
			if port == 0 {
				port = map[bool]int{true: 443, false: 80}[u.Scheme == "https"]
			}
			b, _ := json.Marshal(map[string]any{"key": conn.Key, "host": u.Hostname(), "port": port, "tls": u.Scheme == "https"})

			return template.JS(b)
		},
	}
}
