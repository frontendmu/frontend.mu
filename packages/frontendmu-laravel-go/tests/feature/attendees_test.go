package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheAttendeeRosterCountsMealsOfConfirmedAttendees(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	admin := userWith(t, client, models.User{Name: "admin", Email: new("admin@example.test")}, "access-admin")

	answer := func(name, meal string) models.User {
		user := member(t, client, name)
		client.ActingAs(&user).PostJSON(rsvpURL(event), map[string]any{"meal": meal, "contactMethod": "phone"}).AssertCreated()
		return user
	}
	answer("veggie", "veg")
	answer("nofood", "no_food")
	gone := answer("gone", "non_veg")
	client.ActingAs(&gone).DeleteJSON(rsvpURL(event)).AssertOK()
	// An RSVP from before the meal question.
	early := member(t, client, "early")
	if err := model.Create(client.Context(), &models.Rsvp{UserID: early.ID, EventID: event.ID, Status: "confirmed"}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).Get("/admin/events/"+event.Slug+"/attendees").
		AssertOK().
		AssertInertia("admin/events/attendees").
		AssertProp("mealCounts", map[string]int{"veg": 1, "non_veg": 0, "no_food": 1, "unanswered": 1})
}
