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

// AccessAdmin is the viewAny ability of the event, speaker and sponsor policies.
func AccessAdmin() auth.Ability[models.User] { return permission("access-admin") }

func CreateEvent() auth.Ability[models.User] { return permission("create-event") }
func EditEvent() auth.Ability[models.User]   { return permission("edit-event") }
func DeleteEvent() auth.Ability[models.User] { return permission("delete-event") }

func CreateSession() auth.Ability[models.User] { return permission("create-session") }
func EditSession() auth.Ability[models.User]   { return permission("edit-session") }
func DeleteSession() auth.Ability[models.User] { return permission("delete-session") }

func CreateSpeaker() auth.Ability[models.User] { return permission("create-speaker") }
func EditSpeaker() auth.Ability[models.User]   { return permission("edit-speaker") }
func DeleteSpeaker() auth.Ability[models.User] { return permission("delete-speaker") }

func CreateSponsor() auth.Ability[models.User] { return permission("create-sponsor") }
func EditSponsor() auth.Ability[models.User]   { return permission("edit-sponsor") }
func DeleteSponsor() auth.Ability[models.User] { return permission("delete-sponsor") }

func ViewUsers() auth.Ability[models.User]   { return permission("view-users") }
func EditUser() auth.Ability[models.User]    { return permission("edit-user") }
func DeleteUser() auth.Ability[models.User]  { return permission("delete-user") }
func AssignRoles() auth.Ability[models.User] { return permission("assign-roles") }

// RsvpToEvent lets a member RSVP while the meetup accepts RSVPs, hasn't happened
// (unless FEATURE_RSVP_PAST_EVENTS) and hasn't passed its RSVP closing date.
func RsvpToEvent(event *models.Event) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if err := permission("create-rsvp")(ctx, user); err != nil {
			return err
		}
		return auth.Allow(AcceptsRsvps(ctx, event))
	}
}

// AcceptsRsvps reports whether the meetup takes RSVPs now, whoever asks.
func AcceptsRsvps(ctx context.Context, event *models.Event) bool {
	now := date.Now(ctx)
	closed := event.RsvpClosingDate != nil && event.RsvpClosingDate.Before(now)
	past := event.IsPast(now) && !services.From(ctx).RsvpPastEvents
	return event.AcceptingRsvp && !past && !closed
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
