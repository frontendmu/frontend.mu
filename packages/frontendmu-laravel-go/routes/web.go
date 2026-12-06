package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/rate"
	"go.laravel.com/routing"

	"app/handlers/admin"
	"app/handlers/admin/attendees"
	adminevents "app/handlers/admin/events"
	"app/handlers/admin/photos"
	adminsessions "app/handlers/admin/sessions"
	adminspeakers "app/handlers/admin/speakers"
	adminsponsors "app/handlers/admin/sponsors"
	"app/handlers/admin/users"
	"app/handlers/googleauth"
	"app/handlers/home"
	"app/handlers/meetups"
	"app/handlers/pages"
	"app/handlers/passwordresets"
	"app/handlers/profile"
	"app/handlers/publicapi"
	"app/handlers/registrations"
	"app/handlers/rsvps"
	"app/handlers/sessions"
	"app/handlers/sitemap"
	"app/handlers/speakers"
	"app/handlers/sponsors"
	"app/handlers/team"
	"app/handlers/verification"
	"app/services"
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
	// Failed logins are throttled per email and IP in sessions.Store.
	route.Middleware(middleware.Throttle{Limit: rate.PerHour(20), Bucket: "register"}).Post("/register", registrations.Store)
	route.Get("/auth/google", googleauth.Redirect)
	route.Get("/auth/google/callback", googleauth.Callback)

	if services.SendsMail(cfg) {
		guests := route.Middleware(auth.RedirectIfAuthenticated{})
		resets := guests.Middleware(middleware.Throttle{Limit: rate.PerHour(20), Bucket: "password-reset"})
		guests.Get("/forgot-password", passwordresets.ShowForgotPassword).Name("password.request")
		resets.Post("/forgot-password", passwordresets.SendResetLink).Name("password.email")
		guests.Get("/reset-password/{token}", passwordresets.ShowResetPassword).Name("password.reset")
		resets.Post("/reset-password", passwordresets.ResetPassword).Name("password.update")
	}

	signedIn := route.Middleware(auth.Authenticate{})
	signedIn.Get("/profile", profile.Show).Name("profile.show")
	signedIn.Put("/profile", profile.Update).Name("profile.update")
	if services.SendsMail(cfg) {
		signedIn.Get("/email/verify", verification.Notice).Name("verification.notice")
		signedIn.Post("/email/verification-notification", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		signedIn.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
	}

	route.Get("/api/events/{eventId}/rsvp/status", rsvps.Status).Where("eventId", routing.UUID)
	signedIn.Post("/api/events/{eventId}/rsvp", rsvps.Store).Where("eventId", routing.UUID)
	signedIn.Patch("/api/events/{eventId}/rsvp", rsvps.Update).Where("eventId", routing.UUID)
	signedIn.Delete("/api/events/{eventId}/rsvp", rsvps.Destroy).Where("eventId", routing.UUID)

	backOffice(signedIn)

	route.Fallback(pages.NotFound)
}

// backOffice registers the admin pages and the JSON endpoints behind them.
// Every handler checks its own permission.
func backOffice(route *routing.Router) {
	id := routing.UUID

	route.Get("/admin", admin.Dashboard).Name("admin.dashboard")

	route.Get("/admin/events", adminevents.Index).Name("admin.events.index")
	route.Get("/admin/events/create", adminevents.Create).Name("admin.events.create")
	route.Post("/admin/events", adminevents.Store)
	route.Get("/admin/events/{id}/edit", adminevents.Edit).Where("id", id).Name("admin.events.edit")
	route.Put("/admin/events/{id}", adminevents.Update).Where("id", id)
	route.Delete("/admin/events/{id}", adminevents.Destroy).Where("id", id)
	route.Get("/admin/events/{idOrSlug}/attendees", attendees.Show).Name("admin.events.attendees")
	route.Get("/admin/sponsors/available", adminevents.AvailableSponsors)
	route.Post("/admin/events/{id}/sponsors/{sponsorId}", adminevents.AddSponsor).Where("id", id).Where("sponsorId", id)
	route.Delete("/admin/events/{id}/sponsors/{sponsorId}", adminevents.RemoveSponsor).Where("id", id).Where("sponsorId", id)

	route.Get("/admin/events/{eventId}/sessions", adminsessions.Index).Where("eventId", id)
	route.Post("/admin/events/{eventId}/sessions", adminsessions.Store).Where("eventId", id)
	route.Get("/admin/sessions/{id}", adminsessions.Show).Where("id", id)
	route.Put("/admin/sessions/{id}", adminsessions.Update).Where("id", id)
	route.Delete("/admin/sessions/{id}", adminsessions.Destroy).Where("id", id)
	route.Post("/admin/sessions/{id}/speakers/{speakerId}", adminsessions.AddSpeaker).Where("id", id).Where("speakerId", id)
	route.Delete("/admin/sessions/{id}/speakers/{speakerId}", adminsessions.RemoveSpeaker).Where("id", id).Where("speakerId", id)
	route.Get("/admin/speakers/available", adminsessions.AvailableSpeakers)

	route.Post("/admin/media/presign-upload", photos.Presign)
	route.Post("/admin/events/{eventId}/photos", photos.Store).Where("eventId", id)
	route.Patch("/admin/events/{eventId}/photos/reorder", photos.Reorder).Where("eventId", id)
	route.Patch("/admin/events/{eventId}/photos/{photoId}", photos.Update).Where("eventId", id).Where("photoId", id)
	route.Delete("/admin/events/{eventId}/photos/{photoId}", photos.Destroy).Where("eventId", id).Where("photoId", id)

	route.Get("/admin/speakers", adminspeakers.Index).Name("admin.speakers.index")
	route.Get("/admin/speakers/create", adminspeakers.Create).Name("admin.speakers.create")
	route.Post("/admin/speakers", adminspeakers.Store)
	route.Delete("/admin/speakers/{id}", adminspeakers.Destroy).Where("id", id)

	route.Get("/admin/sponsors", adminsponsors.Index).Name("admin.sponsors.index")
	route.Get("/admin/sponsors/create", adminsponsors.Create).Name("admin.sponsors.create")
	route.Post("/admin/sponsors", adminsponsors.Store)
	route.Get("/admin/sponsors/{id}/edit", adminsponsors.Edit).Where("id", id).Name("admin.sponsors.edit")
	route.Put("/admin/sponsors/{id}", adminsponsors.Update).Where("id", id)
	route.Delete("/admin/sponsors/{id}", adminsponsors.Destroy).Where("id", id)

	route.Get("/admin/users", users.Index).Name("admin.users.index")
	route.Get("/admin/users/{id}/edit", users.Edit).Where("id", id).Name("admin.users.edit")
	route.Put("/admin/users/{id}", users.Update).Where("id", id)
	route.Delete("/admin/users/{id}", users.Destroy).Where("id", id)
}
