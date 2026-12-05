// Package events manages meetups in the back office.
package events

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
	"app/policies"
	"app/transform"
)

var statuses = []string{"published", "draft", "cancelled"}

func Index(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.AccessAdmin()); denied != nil {
		return denied
	}

	status := r.URL.Query().Get("status")
	query := model.Query[models.Event]().OrderByDesc("event_date")
	if slices.Contains(statuses, status) {
		query = query.WhereEq("status", status)
	} else {
		status = "all"
	}
	events, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("admin/events/index", inertia.Props{"events": transform.Events(events), "statusFilter": status})
}

func Create(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateEvent()); denied != nil {
		return denied
	}
	return inertia.Render("admin/events/create", inertia.Props{})
}

// EventForm is the create and edit form. Empty fields arrive as nil and clear
// the column; only the date is required, and only when creating.
type EventForm struct {
	Title           string  `json:"title"`
	EventDate       *string `json:"eventDate"`
	Description     *string `json:"description"`
	Location        *string `json:"location"`
	Venue           *string `json:"venue"`
	StartTime       *string `json:"startTime"`
	EndTime         *string `json:"endTime"`
	SeatsAvailable  *int64  `json:"seatsAvailable"`
	AcceptingRsvp   *bool   `json:"acceptingRsvp"`
	RsvpClosingDate *string `json:"rsvpClosingDate"`
	ParkingLocation *string `json:"parkingLocation"`
	MapURL          *string `json:"mapUrl"`
	Status          *string `json:"status"`
	creating        bool
}

func (f *EventForm) Rules() validation.Rules {
	// DateFormat parses the value, so 2026-02-30 fails here rather than in dayOf.
	date := []validation.Rule{rule.DateFormat(time.DateOnly)}
	if f.creating {
		date = append([]validation.Rule{rule.Required}, date...)
	}
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(3), rule.Max(255)),
		rule.Field(&f.EventDate, date...),
		rule.Field(&f.Location, rule.Max(255)),
		rule.Field(&f.Venue, rule.Max(255)),
		rule.Field(&f.SeatsAvailable, rule.Min(1)),
		rule.Field(&f.RsvpClosingDate, rule.DateFormat(time.DateOnly)),
		rule.Field(&f.ParkingLocation, rule.Max(500)),
		rule.Field(&f.MapURL, rule.Max(500)),
		rule.Field(&f.Status, rule.In(statuses...)),
	)
}

// dayOf parses a date the rules already accepted; nil means no date.
func dayOf(value *string) *time.Time {
	if value == nil {
		return nil
	}
	day, _ := time.Parse(time.DateOnly, *value)
	return &day
}

// values is the update the form makes. The date is left alone when the edit
// form doesn't send one.
func (f *EventForm) values() db.Values {
	values := db.Values{
		"title":             f.Title,
		"description":       f.Description,
		"location":          f.Location,
		"venue":             f.Venue,
		"start_time":        f.StartTime,
		"end_time":          f.EndTime,
		"seats_available":   f.SeatsAvailable,
		"rsvp_closing_date": dayOf(f.RsvpClosingDate),
		"parking_location":  f.ParkingLocation,
		"map_url":           f.MapURL,
	}
	if f.AcceptingRsvp != nil {
		values["accepting_rsvp"] = *f.AcceptingRsvp
	}
	if f.Status != nil {
		values["status"] = *f.Status
	}
	if day := dayOf(f.EventDate); day != nil {
		values["event_date"] = *day
	}
	return values
}

func Store(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateEvent()); denied != nil {
		return denied
	}
	form := EventForm{creating: true}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	day := *dayOf(form.EventDate)
	slug, err := uniqueSlug(r, day)
	if err != nil {
		return web.Fail(err)
	}
	status := "draft"
	if form.Status != nil {
		status = *form.Status
	}
	event := models.Event{
		Title:           form.Title,
		Slug:            slug,
		EventDate:       day,
		Description:     form.Description,
		Location:        form.Location,
		Venue:           form.Venue,
		StartTime:       form.StartTime,
		EndTime:         form.EndTime,
		SeatsAvailable:  form.SeatsAvailable,
		AcceptingRsvp:   form.AcceptingRsvp != nil && *form.AcceptingRsvp,
		RsvpClosingDate: dayOf(form.RsvpClosingDate),
		ParkingLocation: form.ParkingLocation,
		MapURL:          form.MapURL,
		Status:          status,
	}
	if err := model.Create(r, &event); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/admin/events/"+event.ID+"/edit").With("success", "Event created successfully!")
}

// uniqueSlug names a meetup after its month ("2026-may"), numbering later
// meetups in the same month ("2026-may-2"), as the Adonis Event model does.
func uniqueSlug(ctx context.Context, day time.Time) (string, error) {
	base := fmt.Sprintf("%d-%s", day.Year(), strings.ToLower(day.Month().String()))
	taken, err := db.Table("events").WhereLike("slug", base+"%", true).Pluck[string](ctx, "slug")
	if err != nil {
		return "", err
	}
	if !slices.Contains(taken, base) {
		return base, nil
	}
	for n := 2; ; n++ {
		if slug := fmt.Sprintf("%s-%d", base, n); !slices.Contains(taken, slug) {
			return slug, nil
		}
	}
}

func Edit(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditEvent()); denied != nil {
		return denied
	}

	// Sessions without their sponsor, as Adonis loads them here.
	err = model.LoadQuery(r, &event, "sessions", func(q *model.Builder[models.Session]) *model.Builder[models.Session] {
		return q.With("speakers").OrderBy("order")
	})
	if err == nil {
		err = model.LoadQuery(r, &event, "photos", func(q *model.Builder[models.EventPhoto]) *model.Builder[models.EventPhoto] {
			return q.OrderBy("order")
		})
	}
	if err == nil {
		err = model.Load(r, &event, "sponsors")
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/events/edit", inertia.Props{"event": transform.NewEventDetail(&event)})
}

func Update(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditEvent()); denied != nil {
		return denied
	}
	var form EventForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if err := model.Update(r, &event, form.values()); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/meetup/"+event.Slug).With("success", "Event updated successfully!")
}

func Destroy(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.DeleteEvent()); denied != nil {
		return denied
	}
	if err := model.Delete(r, &event); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/events").With("success", "Event deleted successfully!")
}

func AvailableSponsors(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateEvent()); denied != nil {
		return denied
	}
	sponsors, err := model.Query[models.Sponsor]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"sponsors": transform.SponsorSummaries(sponsors)})
}

func AddSponsor(r *web.Request) *web.Response {
	return changeSponsors(r, "Sponsor added to event successfully", func(event *models.Event, sponsorID string) error {
		if _, err := model.Find[models.Sponsor](r, sponsorID); err != nil {
			return err
		}
		return model.AttachWith(r, event, "sponsors", map[string]db.Values{sponsorID: {"created_at": date.Now(r)}})
	})
}

func RemoveSponsor(r *web.Request) *web.Response {
	return changeSponsors(r, "Sponsor removed from event successfully", func(event *models.Event, sponsorID string) error {
		_, err := model.Detach(r, event, "sponsors", sponsorID)
		return err
	})
}

func changeSponsors(r *web.Request, message string, change func(*models.Event, string) error) *web.Response {
	event, err := model.FromRoute[models.Event](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditEvent()); denied != nil {
		return denied
	}
	if err := change(&event, r.PathValue("sponsorId")); err != nil {
		return web.Fail(err)
	}
	if err := model.Load(r, &event, "sponsors"); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"message": message, "sponsors": transform.SponsorSummaries(event.Sponsors)})
}
