package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
	"app/transform"
)

func TestOrganizersSeeThePhoneOfMembersWhoAskedForIt(t *testing.T) {
	phone := new("+230 5123 4567")
	cases := []struct {
		name, status string
		method       *string
		visible      bool
	}{
		{"by phone", "confirmed", new("phone"), true},
		{"by phone, waiting", "waitlist", new("phone"), true},
		{"by phone, cancelled", "cancelled", new("phone"), false},
		{"by email", "confirmed", new("email"), false},
		{"never asked", "confirmed", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			user := models.User{Name: "Ada", Phone: phone, ContactMethod: tc.method}
			got := transform.AdminAttendees([]models.Rsvp{{Status: tc.status, User: &user}})[0].User.Phone
			if (got != nil) != tc.visible {
				t.Errorf("phone visible = %v, want %v", got != nil, tc.visible)
			}
		})
	}
}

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
