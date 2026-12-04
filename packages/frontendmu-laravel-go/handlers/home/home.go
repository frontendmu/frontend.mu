package home

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/seo"
	"app/transform"
)

func Show(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{
		Title:       "Front-End Coders Mauritius",
		Description: "A community of passionate developers in Mauritius. Join us for monthly meetups, workshops, and tech talks.",
		Canonical:   "/",
	})

	events, err := model.Query[models.Event]().
		WhereEq("status", "published").
		OrderByDesc("event_date").
		With("sessions.speakers", "sponsors").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	held := make([]models.Event, 0, len(events))
	for _, event := range events {
		if !event.IsCancelled(now) {
			held = append(held, event)
		}
	}

	userRsvpEventIDs := []string{}
	if user := models.CurrentUser(r); user != nil {
		userRsvpEventIDs, err = db.Table("rsvps").
			WhereEq("user_id", user.ID).
			WhereIn("status", []string{"confirmed", "waitlist"}).
			Pluck[string](r, "event_id")
		if err != nil {
			return web.Fail(err)
		}
	}

	featured, err := model.Query[models.User]().WhereEq("featured", true).OrderBy("name").Limit(12).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	sponsors, err := model.Query[models.Sponsor]().WhereEq("status", "active").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	meetups, err := model.Query[models.Event]().WhereEq("status", "published").Count(r)
	if err != nil {
		return web.Fail(err)
	}
	speakers, err := model.Query[models.User]().Has("sessions").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("home", inertia.Props{
		"events":           transform.Events(held),
		"featuredSpeakers": transform.Speakers(featured),
		"sponsors":         transform.SponsorSummaries(sponsors),
		"stats":            map[string]int{"meetups": meetups, "speakers": speakers, "contributors": 30},
		"userRsvpEventIds": userRsvpEventIDs,
	})
}
