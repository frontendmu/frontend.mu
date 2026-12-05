package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
)

// member creates a member who may RSVP and cancel, with a phone number.
func member(t *testing.T, client *laraveltest.Client, name string) models.User {
	return userWith(t, client, models.User{Name: name, Email: new(name + "@example.test"), Phone: new("+230 5123 4567"), Role: "member"},
		"create-rsvp", "cancel-rsvp")
}

func rsvp(t *testing.T, client *laraveltest.Client, user models.User, event models.Event, status string) {
	t.Helper()
	client.ActingAs(&user).PostJSON("/api/events/"+event.ID+"/rsvp", map[string]any{}).AssertJSONPath("rsvp.status", status)
}

func TestCancellingAWaitlistedRsvpPromotesNobody(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{SeatsAvailable: new(int64(1)), AcceptingRsvp: true})
	first, second, third := member(t, client, "first"), member(t, client, "second"), member(t, client, "third")
	rsvp(t, client, first, event, "confirmed")
	rsvp(t, client, second, event, "waitlist")
	rsvp(t, client, third, event, "waitlist")

	client.ActingAs(&second).DeleteJSON("/api/events/" + event.ID + "/rsvp").AssertOK()

	client.AssertDatabaseHas("rsvps", db.Values{"user_id": first.ID, "status": "confirmed"})
	client.AssertDatabaseHas("rsvps", db.Values{"user_id": second.ID, "status": "cancelled"})
	client.AssertDatabaseHas("rsvps", db.Values{"user_id": third.ID, "status": "waitlist"})
}

func TestCancellingAConfirmedRsvpGivesTheSeatToTheFirstWaiter(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{SeatsAvailable: new(int64(1)), AcceptingRsvp: true})
	first, second := member(t, client, "first"), member(t, client, "second")
	rsvp(t, client, first, event, "confirmed")
	rsvp(t, client, second, event, "waitlist")

	client.ActingAs(&first).DeleteJSON("/api/events/" + event.ID + "/rsvp").AssertOK()

	client.AssertDatabaseHas("rsvps", db.Values{"user_id": second.ID, "status": "confirmed"})
}

func TestAReactivatedRsvpWaitsWhenTheMeetupIsFull(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{SeatsAvailable: new(int64(1)), AcceptingRsvp: true})
	first, second := member(t, client, "first"), member(t, client, "second")
	rsvp(t, client, first, event, "confirmed")
	client.ActingAs(&first).DeleteJSON("/api/events/" + event.ID + "/rsvp").AssertOK()
	rsvp(t, client, second, event, "confirmed")

	rsvp(t, client, first, event, "waitlist")
}
