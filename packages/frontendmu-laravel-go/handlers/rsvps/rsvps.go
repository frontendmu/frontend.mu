// Package rsvps is the JSON API the meetup page calls to RSVP and cancel.
package rsvps

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/transform"
)

func message(status int, text string) *web.Response {
	return web.JSON(map[string]string{"message": text}).WithStatus(status)
}

// Status tells the page whether the visitor holds an active RSVP. Guests get none.
func Status(r *web.Request) *web.Response {
	none := map[string]any{"hasRsvp": false, "rsvp": nil}
	user := models.CurrentUser(r)
	if user == nil {
		return web.JSON(none)
	}
	rsvp, err := active(r, user.ID, r.PathValue("eventId"))
	if db.IsNotFound(err) {
		return web.JSON(none)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"hasRsvp": true, "rsvp": transform.NewRsvp(&rsvp)})
}

func active(ctx context.Context, userID, eventID string) (models.Rsvp, error) {
	return model.Query[models.Rsvp]().
		WhereEq("user_id", userID).
		WhereEq("event_id", eventID).
		WhereNe("status", "cancelled").
		First(ctx)
}

type StoreRsvp struct {
	Phone *string `json:"phone"`
}

func (f *StoreRsvp) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Phone, models.PhoneRules...))
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	event, err := model.FromRoute[models.Event](r, "eventId")
	if err != nil {
		return web.Fail(err)
	}

	if allowed, err := auth.Can(r, policies.RsvpToEvent(&event)); err != nil {
		return web.Fail(err)
	} else if !allowed {
		return message(http.StatusForbidden, "This event is not accepting RSVPs at this time.")
	}

	form, err := r.Validate[StoreRsvp]()
	if invalid, ok := err.(*web.InputError); ok {
		// The phone modal shows errors.phone, so send it as one message.
		first := invalid.Fields[0].Messages[0]
		return web.JSON(map[string]any{"message": first, "errors": map[string]string{"phone": first}}).
			WithStatus(http.StatusUnprocessableEntity)
	}
	if err != nil {
		return web.Fail(err)
	}

	if !user.HasPhone() {
		if form.Phone == nil {
			return web.JSON(map[string]any{
				"code":    "PHONE_REQUIRED",
				"message": "Please add a phone number before RSVPing so we know you’re a real human.",
				"errors":  map[string]string{"phone": "A phone number is required to RSVP."},
			}).WithStatus(http.StatusUnprocessableEntity)
		}
		if err := model.Update(r, user, db.Values{"phone": *form.Phone}); err != nil {
			return web.Fail(err)
		}
	}

	existing, err := model.Query[models.Rsvp]().WhereEq("user_id", user.ID).WhereEq("event_id", event.ID).First(r)
	switch {
	case err == nil && existing.Status == "cancelled":
		// As in Adonis, a reactivated RSVP is confirmed even when the seats are gone.
		if err := model.Update(r, &existing, db.Values{"status": "confirmed"}); err != nil {
			return web.Fail(err)
		}
		return web.JSON(map[string]any{"message": "Your RSVP has been reactivated.", "rsvp": transform.NewRsvp(&existing)})
	case err == nil:
		return web.JSON(map[string]any{"message": "You have already RSVPd to this event.", "rsvp": transform.NewRsvp(&existing)}).
			WithStatus(http.StatusConflict)
	case !db.IsNotFound(err):
		return web.Fail(err)
	}

	// The seat count and the insert share a transaction, so two members can't
	// both take the last seat.
	rsvp, err := db.TransactionValue(r, func(ctx context.Context) (models.Rsvp, error) {
		locked, err := model.Query[models.Event]().WhereEq("id", event.ID).LockForUpdate().First(ctx)
		if err != nil {
			return models.Rsvp{}, err
		}
		status := "confirmed"
		if locked.SeatsAvailable != nil && *locked.SeatsAvailable > 0 {
			taken, err := model.Query[models.Rsvp]().WhereEq("event_id", event.ID).WhereEq("status", "confirmed").Count(ctx)
			if err != nil {
				return models.Rsvp{}, err
			}
			if int64(taken) >= *locked.SeatsAvailable {
				status = "waitlist"
			}
		}
		rsvp := models.Rsvp{UserID: user.ID, EventID: event.ID, Status: status}
		return rsvp, model.Create(ctx, &rsvp)
	})
	if err != nil {
		return web.Fail(err)
	}

	text := "You have successfully RSVPd to this event!"
	if rsvp.Status == "waitlist" {
		text = "The event is full. You have been added to the waitlist."
	}
	return web.Created(map[string]any{"message": text, "rsvp": transform.NewRsvp(&rsvp)})
}

// Destroy cancels the member's RSVP and gives a freed seat to the longest-waiting
// member on the waitlist.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	eventID := r.PathValue("eventId")

	rsvp, err := model.Query[models.Rsvp]().WhereEq("user_id", user.ID).WhereEq("event_id", eventID).First(r)
	if db.IsNotFound(err) {
		return message(http.StatusNotFound, "RSVP not found.")
	}
	if err != nil {
		return web.Fail(err)
	}
	if allowed, err := auth.Can(r, policies.CancelRsvp(&rsvp)); err != nil {
		return web.Fail(err)
	} else if !allowed {
		return message(http.StatusForbidden, "You are not authorized to cancel this RSVP.")
	}

	if err := model.Update(r, &rsvp, db.Values{"status": "cancelled"}); err != nil {
		return web.Fail(err)
	}

	event, err := model.Find[models.Event](r, eventID)
	if err != nil {
		return web.Fail(err)
	}
	if event.SeatsAvailable != nil && *event.SeatsAvailable > 0 {
		next, err := model.Query[models.Rsvp]().WhereEq("event_id", event.ID).WhereEq("status", "waitlist").OrderBy("created_at").First(r)
		if err == nil {
			err = model.Update(r, &next, db.Values{"status": "confirmed"})
		}
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
	}

	return message(http.StatusOK, "Your RSVP has been cancelled.")
}
