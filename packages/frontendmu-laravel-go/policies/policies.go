// Package policies holds the abilities the Adonis bouncer policies and
// abilities define (app/policies, app/abilities). Each one checks an RBAC
// permission of the signed-in user.
package policies

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"

	"app/models"
	"app/rbac"
	"app/services"
)

func permission(name string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := rbac.Can(ctx, user.ID, name)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}

// AccessAdmin is the viewAny ability of the event, speaker, sponsor and user policies.
func AccessAdmin() auth.Ability[models.User] { return permission("access-admin") }

func CreateEvent() auth.Ability[models.User] { return permission("create-event") }
func EditEvent() auth.Ability[models.User]   { return permission("edit-event") }
func DeleteEvent() auth.Ability[models.User] { return permission("delete-event") }

func CreateSpeaker() auth.Ability[models.User] { return permission("create-speaker") }
func EditSpeaker() auth.Ability[models.User]   { return permission("edit-speaker") }
func DeleteSpeaker() auth.Ability[models.User] { return permission("delete-speaker") }

// RsvpToEvent lets a member RSVP while the meetup accepts RSVPs, hasn't happened
// (unless FEATURE_RSVP_PAST_EVENTS) and hasn't passed its RSVP closing date.
func RsvpToEvent(event *models.Event) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := permission("create-rsvp")(ctx, user); err != nil {
			return err
		}
		now := date.Now(ctx)
		closed := event.RsvpClosingDate != nil && event.RsvpClosingDate.Before(now)
		past := event.IsPast(now) && !services.From(ctx).RsvpPastEvents
		return auth.Allow(event.AcceptingRsvp && !past && !closed)
	}
}

// CancelRsvp lets members cancel their own RSVP.
func CancelRsvp(rsvp *models.Rsvp) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := permission("cancel-rsvp")(ctx, user); err != nil {
			return err
		}
		return auth.Allow(user.ID == rsvp.UserID)
	}
}
