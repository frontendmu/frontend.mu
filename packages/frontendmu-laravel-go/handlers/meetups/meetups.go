package meetups

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/models"
	"app/policies"
	"app/seo"
	"app/transform"
)

var (
	uuid    = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	digits  = regexp.MustCompile(`^\d+$`)
	spacing = regexp.MustCompile(`\s+`)
)

func sessionsInOrder(q *model.Builder[models.EventSession]) *model.Builder[models.EventSession] {
	return q.OrderBy("order").With("speakers", "sponsor")
}

func Index(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{
		Title:       "All Meetups",
		Description: "Every coders.mu meetup — past, upcoming, sessions, and speakers. Browse the full history of Front-End Coders Mauritius.",
		Canonical:   "/meetups",
	})

	events, err := model.Query[models.Event]().
		WhereEq("status", "published").
		OrderByDesc("event_date").
		WithQuery("sessions", sessionsInOrder).
		// One photo per meetup (the lowest order) for the card's cover thumbnail.
		WithQuery("photos", func(q *model.Builder[models.EventPhoto]) *model.Builder[models.EventPhoto] {
			return q.OrderBy("order").Limit(1)
		}).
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

	canCreate, err := auth.Can(r, policies.CreateEvent())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("meetups/index", inertia.Props{
		"meetups":   transform.Events(held),
		"canCreate": canCreate,
	})
}

// Attendee is the public view of an RSVP: first name and last initial.
type Attendee struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	AvatarURL      *string `json:"avatarUrl"`
	GithubUsername *string `json:"githubUsername"`
}

// RsvpDetails prefill the RSVP dialog from the signed-in member's profile.
type RsvpDetails struct {
	Meal          *string `json:"meal"`
	ContactMethod *string `json:"contactMethod"`
	Phone         *string `json:"phone"`
	Email         *string `json:"email"`
}

// Show renders a meetup by UUID or slug. The old site's numeric meetup ids are
// gone for good (410), so search engines drop them faster than on a 404.
func Show(r *web.Request) *web.Response {
	key := r.PathValue("idOrSlug")
	if digits.MatchString(key) {
		return web.Text("Gone").WithStatus(http.StatusGone)
	}
	column := "slug"
	if uuid.MatchString(key) {
		column = "id"
	}

	event, err := model.Query[models.Event]().
		WhereEq(column, key).
		WhereEq("status", "published").
		WithQuery("sessions", sessionsInOrder).
		WithQuery("photos", func(q *model.Builder[models.EventPhoto]) *model.Builder[models.EventPhoto] {
			return q.OrderBy("order")
		}).
		With("sponsors").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return pages.Missing(r, "Not found", http.StatusNotFound)
		}
		return web.Fail(err)
	}

	confirmed, err := model.Query[models.Rsvp]().
		WhereEq("event_id", event.ID).
		WhereEq("status", "confirmed").
		With("user").
		OrderBy("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	// Rounded to the UTC day, so the public trend can't be matched to people.
	rsvpedAt := make([]string, len(confirmed))
	for i, rsvp := range confirmed {
		day := rsvp.CreatedAt.UTC().Truncate(24 * time.Hour)
		rsvpedAt[i] = day.Format("2006-01-02T15:04:05.000Z")
	}
	// Two days before the first RSVP's day, never its exact time.
	openAt := transform.ISOTime(date.Now(r))
	if len(confirmed) > 0 {
		openAt = transform.ISOTime(confirmed[0].CreatedAt.UTC().Truncate(24*time.Hour).AddDate(0, 0, -2))
	}
	var closeAt *string
	if event.RsvpClosingDate != nil {
		closeAt = new(transform.ISOTime(*event.RsvpClosingDate))
	}

	var userRsvp *transform.Rsvp
	var rsvpDetails *RsvpDetails
	canEdit := false
	attendees := make([]Attendee, len(confirmed))
	if user := models.CurrentUser(r); user != nil {
		rsvpDetails = &RsvpDetails{Meal: user.MealPreference, ContactMethod: user.ContactMethod, Phone: user.Phone, Email: user.Email}
		rsvp, err := model.Query[models.Rsvp]().
			WhereEq("user_id", user.ID).
			WhereEq("event_id", event.ID).
			WhereNe("status", "cancelled").
			First(r)
		if err == nil {
			userRsvp = new(transform.NewRsvp(&rsvp))
		} else if !db.IsNotFound(err) {
			return web.Fail(err)
		}
		if canEdit, err = auth.Can(r, policies.EditEvent()); err != nil {
			return web.Fail(err)
		}
		for i, rsvp := range confirmed {
			attendees[i] = Attendee{
				ID:             rsvp.User.ID,
				Name:           truncateName(rsvp.User.Name),
				AvatarURL:      rsvp.User.Avatar(),
				GithubUsername: rsvp.User.GithubUsername,
			}
		}
	} else {
		for i, rsvp := range confirmed {
			attendees[i] = Attendee{ID: "anon-" + strconv.Itoa(i), Name: truncateName(rsvp.User.Name)}
		}
	}

	description := ""
	if event.Description != nil {
		description = seo.PlainText(*event.Description, 200)
	}
	if description == "" {
		description = "Details, sessions and RSVP for " + event.Title + " on coders.mu."
	}
	coverImage := ""
	if event.CoverImageURL != nil {
		coverImage = *event.CoverImageURL
	}
	seo.Set(r, seo.Input{
		Title:       event.Title,
		Description: description,
		Canonical:   "/meetup/" + event.Slug,
		OgType:      "article",
		OgImage:     coverImage,
	})

	return inertia.Render("meetups/show", inertia.Props{
		"meetup":       transform.NewEventDetail(&event),
		"userRsvp":     userRsvp,
		"rsvpDetails":  rsvpDetails,
		"canRsvp":      policies.AcceptsRsvps(r, &event),
		"rsvpCount":    len(confirmed),
		"canEdit":      canEdit,
		"attendees":    attendees,
		"rsvpedAtList": rsvpedAt,
		"timeline": map[string]*string{
			"rsvpOpenAt":  &openAt,
			"rsvpCloseAt": closeAt,
			"eventAt":     new(transform.ISOTime(event.EventDate)),
		},
	})
}

// truncateName keeps the first name and the last name's initial.
func truncateName(full string) string {
	if full == "" {
		return "Anonymous"
	}
	parts := spacing.Split(strings.TrimSpace(full), -1)
	if len(parts) == 1 {
		return parts[0]
	}
	initial, _ := utf8.DecodeRuneInString(parts[len(parts)-1])
	return parts[0] + " " + string(initial) + "."
}
