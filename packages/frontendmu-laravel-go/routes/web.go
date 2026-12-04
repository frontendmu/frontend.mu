package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/googleauth"
	"app/handlers/home"
	"app/handlers/meetups"
	"app/handlers/pages"
	"app/handlers/profile"
	"app/handlers/publicapi"
	"app/handlers/registrations"
	"app/handlers/rsvps"
	"app/handlers/sessions"
	"app/handlers/sitemap"
	"app/handlers/speakers"
	"app/handlers/sponsors"
	"app/handlers/team"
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
	route.Get("/register", registrations.Create).Name("register")
	route.Post("/register", registrations.Store)
	route.Get("/auth/google", googleauth.Redirect)
	route.Get("/auth/google/callback", googleauth.Callback)

	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Get("/profile", profile.Show).Name("profile.show")
	signedIn.Put("/profile", profile.Update).Name("profile.update")

	route.Get("/api/events/{eventId}/rsvp/status", rsvps.Status).Where("eventId", routing.UUID)
	signedIn.Post("/api/events/{eventId}/rsvp", rsvps.Store).Where("eventId", routing.UUID)
	signedIn.Delete("/api/events/{eventId}/rsvp", rsvps.Destroy).Where("eventId", routing.UUID)

	route.Fallback(pages.NotFound)
}
