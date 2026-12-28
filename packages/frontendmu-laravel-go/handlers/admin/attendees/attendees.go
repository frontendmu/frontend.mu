// Package attendees shows a meetup's full RSVP roster to admins.
package attendees

import (
	"regexp"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
	"app/policies"
	"app/transform"
)

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func Show(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.AccessAdmin()); denied != nil {
		return denied
	}

	key := r.PathValue("idOrSlug")
	column := "slug"
	if uuid.MatchString(key) {
		column = "id"
	}
	event, err := model.Query[models.Event]().WhereEq(column, key).First(r)
	if err != nil {
		return web.Fail(err)
	}

	rsvps, err := model.Query[models.Rsvp]().WhereEq("event_id", event.ID).With("user").OrderByDesc("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	counts := map[string]int{"total": len(rsvps), "confirmed": 0, "waitlist": 0, "cancelled": 0}
	// Catering only needs numbers for people who hold a seat.
	meals := map[string]int{"veg": 0, "non_veg": 0, "no_food": 0, "unanswered": 0}
	openAt := transform.ISOTime(date.Now(r))
	var firstConfirmed *models.Rsvp
	for i, rsvp := range rsvps {
		counts[rsvp.Status]++
		if rsvp.Status != "confirmed" {
			continue
		}
		if rsvp.Meal == nil {
			meals["unanswered"]++
		} else {
			meals[*rsvp.Meal]++
		}
		if firstConfirmed == nil || rsvp.CreatedAt.Before(firstConfirmed.CreatedAt) {
			firstConfirmed = &rsvps[i]
		}
	}
	if firstConfirmed != nil {
		openAt = transform.ISOTime(firstConfirmed.CreatedAt.AddDate(0, 0, -2))
	}
	var closeAt *string
	if event.RsvpClosingDate != nil {
		closeAt = new(transform.ISOTime(*event.RsvpClosingDate))
	}

	return inertia.Render("admin/events/attendees", inertia.Props{
		"event":      transform.NewEventDetail(&event),
		"attendees":  transform.AdminAttendees(rsvps),
		"counts":     counts,
		"mealCounts": meals,
		"timeline": map[string]*string{
			"rsvpOpenAt":  &openAt,
			"rsvpCloseAt": closeAt,
			"eventAt":     new(transform.ISOTime(event.EventDate)),
		},
	})
}
