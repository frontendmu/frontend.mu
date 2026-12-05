// Package pages serves the static content pages and the not-found page.
package pages

import (
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/seo"
)

// Static renders a page component that needs no props beyond the shared ones.
func Static(component string, meta seo.Input) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		seo.Set(r, meta)
		return inertia.Render(component, inertia.Props{})
	}
}

// NotFound answers unmatched URLs: JSON under /api/, otherwise the noindexed
// not-found page.
func NotFound(r *web.Request) *web.Response {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]string{
			"error":   "not_found",
			"message": "Route not found: " + r.Method + " " + r.URL.Path,
		}).WithStatus(http.StatusNotFound)
	}
	return Missing(r, "Page not found", http.StatusNotFound)
}

// Missing renders the not-found page with the given title and status.
func Missing(r *web.Request, title string, status int) *web.Response {
	seo.Set(r, seo.Input{Title: title, Noindex: new(true)})
	return inertia.Render("errors/not_found", inertia.Props{}).WithStatus(status)
}

var Meta = map[string]seo.Input{
	"sponsor-us": {
		Title:       "Sponsor us",
		Description: "Support coders.mu by sponsoring a meetup. Help fund venues, food, equipment, and travel for speakers.",
		Canonical:   "/sponsor-us",
	},
	"about": {
		Title:       "About",
		Description: "About Front-End Coders Mauritius — who we are, what we do, and the values that drive our monthly meetups.",
		Canonical:   "/about",
	},
	"community": {
		Title:       "Community",
		Description: "Join the coders.mu community on Discord, GitHub, WhatsApp, Twitter, Instagram, and LinkedIn.",
		Canonical:   "/community",
	},
	"branding": {
		Title:       "Branding",
		Description: "Logos, colours, and brand assets for partners and contributors using the coders.mu identity.",
		Canonical:   "/branding",
	},
	"history": {
		Title:       "History",
		Description: "The story of Front-End Coders Mauritius — how the community started and how it has grown.",
		Canonical:   "/history",
	},
	"contribute": {
		Title:       "Contribute",
		Description: "Help build coders.mu — submit talks, contribute to the open-source site, organise a meetup, or sponsor an event.",
		Canonical:   "/contribute",
	},
	"coding-guidelines": {
		Title:       "Coding guidelines",
		Description: "Conventions, style rules, and patterns the coders.mu site is built with.",
		Canonical:   "/coding-guidelines",
	},
	"code-of-conduct": {
		Title:       "Code of Conduct",
		Description: "The expectations we hold for everyone participating in the coders.mu community — at meetups, online, and in the repo.",
		Canonical:   "/code-of-conduct",
	},
	"api-docs": {
		Title:       "Public API",
		Description: "Documentation for the public, read-only coders.mu API — perfect for embedding upcoming meetups on your own site.",
		Canonical:   "/api-docs",
	},
	"privacy": {
		Title:       "Privacy",
		Description: "How coders.mu handles your personal data — what we collect, why, and how to ask us to remove it.",
		Canonical:   "/privacy",
	},
	"terms": {
		Title:       "Terms",
		Description: "The rules of the road for using coders.mu — what we expect of you, what you can expect of us.",
		Canonical:   "/terms",
	},
}
