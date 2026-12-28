// Package rsvps is the JSON API the meetup page calls to RSVP and cancel.
package rsvps

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/transform"
)

const alreadyRsvpd = "You have already RSVPd to this event."

// errAlreadyRsvpd stops a request that another one of the member's overtook.
var errAlreadyRsvpd = errors.New("already RSVPd")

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

// Details are the answers the RSVP dialog collects: a meal for the caterers,
// and how organizers reach the member before the meetup.
type Details struct {
	Meal          string  `json:"meal"`
	ContactMethod string  `json:"contactMethod"`
	Phone         *string `json:"phone"`
}

func (f *Details) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Meal, rule.Required, rule.In(models.Meals...)),
		rule.Field(&f.ContactMethod, rule.Required, rule.In(models.ContactMethods...)),
		rule.Field(&f.Phone, models.PhoneRules...),
	)
}

// details validates the dialog's answers. A non-nil response is the error to
// send. A phone the request leaves out is the one already on the profile.
func details(r *web.Request, user *models.User) (Details, *web.Response) {
	form, err := r.Validate[Details]()
	if err != nil {
		return Details{}, web.Fail(err)
	}
	switch {
	case form.ContactMethod == "email" && (user.Email == nil || *user.Email == ""):
		return Details{}, web.Invalid("contactMethod", "Your account has no email address, so choose phone.")
	case form.ContactMethod == "phone" && form.Phone == nil && !user.HasPhone():
		return Details{}, web.Invalid("phone", "Add a phone number so organizers can reach you.")
	}
	return form, nil
}

// remember saves the answers on the member's profile, to prefill their next RSVP.
func remember(ctx context.Context, user *models.User, form Details) error {
	values := db.Values{"meal_preference": form.Meal, "contact_method": form.ContactMethod}
	if form.Phone != nil {
		values["phone"] = *form.Phone
	}
	return model.Update(ctx, user, values)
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
	if user.AwaitsVerification() && services.SendsMail(config.From(r)) {
		return web.JSON(map[string]string{
			"code":    "EMAIL_UNVERIFIED",
			"message": "Please verify your email address before you RSVP. Check your inbox for the link.",
		}).WithStatus(http.StatusForbidden)
	}

	form, invalid := details(r, user)
	if invalid != nil {
		return invalid
	}

	existing, err := model.Query[models.Rsvp]().WhereEq("user_id", user.ID).WhereEq("event_id", event.ID).First(r)
	switch {
	case err == nil && existing.Status == "cancelled":
		// A reactivated RSVP takes a seat only if one is free, like a new one.
		err := db.Transaction(r, func(ctx context.Context) error {
			status, err := seatFor(ctx, event.ID)
			if err != nil {
				return err
			}
			// Read again now that the meetup is locked: the member's own new
			// seat must not count as taken by someone else.
			if existing, err = model.Find[models.Rsvp](ctx, existing.ID); err != nil {
				return err
			}
			if existing.Status != "cancelled" {
				return errAlreadyRsvpd
			}
			if err := model.Update(ctx, &existing, db.Values{"status": status, "meal": form.Meal}); err != nil {
				return err
			}
			return remember(ctx, user, form)
		})
		if errors.Is(err, errAlreadyRsvpd) {
			return message(http.StatusConflict, alreadyRsvpd)
		}
		if err != nil {
			return web.Fail(err)
		}
		text := "Your RSVP has been reactivated."
		if existing.Status == "waitlist" {
			text = "The event is full. You have been added to the waitlist."
		}
		return web.JSON(map[string]any{"message": text, "rsvp": transform.NewRsvp(&existing)})
	case err == nil:
		return message(http.StatusConflict, alreadyRsvpd)
	case !db.IsNotFound(err):
		return web.Fail(err)
	}

	rsvp, err := db.TransactionValue(r, func(ctx context.Context) (models.Rsvp, error) {
		status, err := seatFor(ctx, event.ID)
		if err != nil {
			return models.Rsvp{}, err
		}
		rsvp := models.Rsvp{UserID: user.ID, EventID: event.ID, Status: status, Meal: &form.Meal}
		if err := model.Create(ctx, &rsvp); err != nil {
			return rsvp, err
		}
		return rsvp, remember(ctx, user, form)
	})
	if db.IsUniqueViolation(err) {
		// The member's other request got there first.
		return message(http.StatusConflict, alreadyRsvpd)
	}
	if err != nil {
		return web.Fail(err)
	}

	text := "You have successfully RSVPd to this event!"
	if rsvp.Status == "waitlist" {
		text = "The event is full. You have been added to the waitlist."
	}
	return web.Created(map[string]any{"message": text, "rsvp": transform.NewRsvp(&rsvp)})
}

// Update changes the answers on the member's RSVP. Only while the meetup takes
// RSVPs, so the caterers' numbers settle once RSVPs close.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	event, err := model.FromRoute[models.Event](r, "eventId")
	if err != nil {
		return web.Fail(err)
	}

	if allowed, err := auth.Can(r, policies.RsvpToEvent(&event)); err != nil {
		return web.Fail(err)
	} else if !allowed {
		return message(http.StatusForbidden, "RSVPs for this event can no longer be changed.")
	}

	form, invalid := details(r, user)
	if invalid != nil {
		return invalid
	}

	rsvp, err := active(r, user.ID, event.ID)
	if db.IsNotFound(err) {
		return message(http.StatusNotFound, "RSVP not found.")
	}
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &rsvp, db.Values{"meal": form.Meal}); err != nil {
			return err
		}
		return remember(ctx, user, form)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"message": "Your RSVP details have been updated.", "rsvp": transform.NewRsvp(&rsvp)})
}

// seatFor locks the meetup and returns "confirmed" while it has a free seat
// (or no seat limit), else "waitlist". Call it in the transaction that writes
// the RSVP, so two members can't both take the last seat.
func seatFor(ctx context.Context, eventID string) (string, error) {
	event, err := model.Query[models.Event]().WhereEq("id", eventID).LockForUpdate().First(ctx)
	if err != nil || event.SeatsAvailable == nil || *event.SeatsAvailable <= 0 {
		return "confirmed", err
	}
	taken, err := model.Query[models.Rsvp]().WhereEq("event_id", eventID).WhereEq("status", "confirmed").Count(ctx)
	if err != nil || int64(taken) < *event.SeatsAvailable {
		return "confirmed", err
	}
	return "waitlist", nil
}

// Destroy cancels the member's RSVP. When that frees a confirmed seat, the
// longest-waiting member on the waitlist gets it, in the same transaction.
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

	err = db.Transaction(r, func(ctx context.Context) error {
		event, err := model.Query[models.Event]().WhereEq("id", eventID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		current, err := model.Find[models.Rsvp](ctx, rsvp.ID)
		if err != nil {
			return err
		}
		freed := current.Status == "confirmed"
		if err := model.Update(ctx, &current, db.Values{"status": "cancelled"}); err != nil {
			return err
		}
		if !freed || event.SeatsAvailable == nil || *event.SeatsAvailable <= 0 {
			return nil
		}
		next, err := model.Query[models.Rsvp]().WhereEq("event_id", eventID).WhereEq("status", "waitlist").OrderBy("created_at").First(ctx)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		return model.Update(ctx, &next, db.Values{"status": "confirmed"})
	})
	if err != nil {
		return web.Fail(err)
	}
	return message(http.StatusOK, "Your RSVP has been cancelled.")
}
