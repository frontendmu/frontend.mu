package sitemap

import (
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/seo"
)

var staticPaths = []string{
	"/", "/meetups", "/speakers", "/sponsors", "/sponsor-us", "/team", "/about",
	"/community", "/contribute", "/branding", "/history", "/code-of-conduct",
	"/coding-guidelines", "/api-docs", "/privacy", "/terms",
}

type entry struct {
	loc     string
	lastmod *time.Time
}

type speakerRow struct {
	UserID          string
	LatestSessionAt *time.Time
}

func Show(r *web.Request) *web.Response {
	entries := make([]entry, 0, len(staticPaths))
	for _, path := range staticPaths {
		entries = append(entries, entry{loc: seo.CanonicalURL(r, path)})
	}

	events, err := model.Query[models.Event]().WhereEq("status", "published").OrderByDesc("event_date").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, event := range events {
		if event.Slug != "" {
			entries = append(entries, entry{loc: seo.CanonicalURL(r, "/meetup/"+event.Slug), lastmod: event.UpdatedAt})
		}
	}

	// A speaker's lastmod is their latest session, not users.updated_at, which
	// changes on every login and profile edit that don't touch the public page.
	speakers, err := db.Table("event_session_user").
		Join("event_sessions", "event_sessions.id", "=", "event_session_user.event_session_id").
		Select("event_session_user.user_id").
		SelectRaw("MAX(COALESCE(event_sessions.updated_at, event_sessions.created_at)) as latest_session_at").
		GroupBy("event_session_user.user_id").
		Get[speakerRow](r)
	if err != nil {
		return web.Fail(err)
	}
	for _, speaker := range speakers {
		entries = append(entries, entry{loc: seo.CanonicalURL(r, "/speaker/"+speaker.UserID), lastmod: speaker.LatestSessionAt})
	}

	return web.Text(render(entries)).
		WithHeader("Content-Type", "application/xml; charset=utf-8").
		WithHeader("Cache-Control", "public, max-age=3600")
}

var xmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")

func render(entries []entry) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	for _, e := range entries {
		b.WriteString("\n  <url>\n    <loc>" + xmlEscaper.Replace(e.loc) + "</loc>")
		if e.lastmod != nil {
			b.WriteString("\n    <lastmod>" + e.lastmod.UTC().Format("2006-01-02T15:04:05.000Z") + "</lastmod>")
		}
		b.WriteString("\n  </url>")
	}
	b.WriteString("\n</urlset>")
	return b.String()
}
