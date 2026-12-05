package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/media"
	"app/models"
	"app/rbac"
	"app/resources"
	"app/routes"
	"app/security"
	"app/seo"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Only the public meetups API is open to other origins, as in the Adonis CORS config.
			m.Replace(middleware.HandleCORS{Paths: []string{"api/public/*"}})
			// In production Caddy proxies to the app over the compose network, so
			// trust X-Forwarded-* from private addresses (https URLs, visitor IPs).
			m.Proxies = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}

			m.Web.Append(security.Headers{})
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(security.CanonicalURL{})
			m.Web.Append(inertia.Middleware{Share: share})
			m.Web.Append(seo.Defaults{})
		},
		Users: []laravel.UserProvider{laravel.Users[models.User](auth.ModelUsers[models.User]{})},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	media.ConfigureDisk(cfg, env)
	// The Adonis database that adonis:import reads, once, at the switch-over.
	cfg.Database.Connections = map[string]config.Connection{
		"adonis": {URL: env.String("ADONIS_DATABASE_URL", "")},
	}
}

// share builds the props every page receives.
func share(r *web.Request) (inertia.Props, error) {
	settings := services.From(r)
	session := r.Session()

	flash := map[string]string{}
	for _, key := range []string{"error", "success"} {
		if value, ok := session.Value[string](key); ok {
			flash[key] = value
		}
	}

	sendsMail := services.SendsMail(config.From(r))
	var user any
	if current := models.CurrentUser(r); current != nil {
		roles, err := rbac.Roles(r, current.ID)
		if err != nil {
			return nil, err
		}
		user = map[string]any{
			"id":              current.ID,
			"name":            current.Name,
			"email":           current.Email,
			"avatarUrl":       current.AvatarURL,
			"githubUsername":  current.GithubUsername,
			"hasPhone":        current.HasPhone(),
			"mustVerifyEmail": sendsMail && current.EmailVerifiedAt == nil,
			"roles":           roles,
		}
	}

	return inertia.Props{
		"flash": inertia.Always(flash),
		"auth": inertia.Always(map[string]any{
			"isAuthenticated": user != nil,
			"user":            user,
			"providers":       map[string]bool{"google": settings.GoogleLogin, "passwordReset": sendsMail},
			"csrfToken":       session.Token(),
		}),
		"featureFlags": map[string]bool{"rsvpPastEvents": settings.RsvpPastEvents},
		// Empty without TURNSTILE_SITE_KEY; the forms then show no widget.
		"turnstileSiteKey": settings.TurnstileSiteKey,
	}, nil
}
