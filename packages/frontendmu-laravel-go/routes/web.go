package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/home"
	"app/handlers/meetups"
	"app/handlers/pages"
	"app/handlers/publicapi"
	"app/handlers/sessions"
	"app/handlers/sitemap"
	"app/handlers/speakers"
	"app/handlers/sponsors"
	"app/handlers/team"
	"app/seo"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Prefix("/api/public/v1").Group(func(route *routing.Router) {
		route.Get("/meetups", publicapi.Index)
		route.Get("/meetups/next", publicapi.Next)
		route.Get("/meetups/{idOrSlug}", publicapi.Show)
	})

	route.Get("/sitemap.xml", sitemap.Show).Name("sitemap")

	// Legacy snake_case slugs from the old Directus/Nuxt site.
	route.PermanentRedirect("/code_of_conduct", "/code-of-conduct")
	route.PermanentRedirect("/coding_guidelines", "/coding-guidelines")

	route.Get("/", home.Show).Name("home")
	route.Get("/meetups", meetups.Index).Name("meetups.index")
	route.Get("/meetup/{idOrSlug}", meetups.Show).Name("meetups.show")
	route.Get("/speakers", speakers.Index).Name("speakers.index")
	route.Get("/speaker/{id}", speakers.Show).Where("id", routing.UUID).Name("speakers.show")
	route.Get("/sponsors", sponsors.Index).Name("sponsors.index")
	route.Get("/sponsor/{id}", sponsors.Show).Where("id", routing.UUID).Name("sponsors.show")
	route.Get("/team", team.Show).Name("team")

	for _, path := range []string{
		"sponsor-us", "about", "community", "branding", "history", "contribute",
		"code-of-conduct", "coding-guidelines", "api-docs", "privacy", "terms",
	} {
		route.Get("/"+path, pages.Static(path, pages.Meta[path]))
	}

	route.Get("/login", sessions.Create).Name("login")
	route.Post("/login", sessions.Store)
	route.Post("/logout", sessions.Destroy)
	route.Get("/register", pages.Static("auth/register", seo.Input{})).Name("register")

	route.Fallback(pages.NotFound)
}
