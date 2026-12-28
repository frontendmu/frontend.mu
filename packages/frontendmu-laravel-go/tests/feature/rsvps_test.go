package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// member creates a member who may RSVP and cancel, with a phone number.
func member(t *testing.T, client *laraveltest.Client, name string) models.User {
	return userWith(t, client, models.User{Name: name, Email: new(name + "@example.test"), Phone: new("+230 5123 4567")},
		"create-rsvp", "cancel-rsvp")
}

func rsvpURL(event models.Event) string { return "/api/events/" + event.ID + "/rsvp" }

func rsvp(t *testing.T, client *laraveltest.Client, user models.User, event models.Event, status string) {
	t.Helper()
	client.ActingAs(&user).PostJSON(rsvpURL(event), map[string]any{"meal": "veg", "contactMethod": "phone"}).
		AssertJSONPath("rsvp.status", status)
}

func TestAnRsvpNeedsAMealAndAWayToReachTheMember(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	ada := member(t, client, "ada")

	client.ActingAs(&ada).PostJSON(rsvpURL(event), map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("meal", "contactMethod")
	client.ActingAs(&ada).PostJSON(rsvpURL(event), map[string]any{"meal": "pizza", "contactMethod": "pigeon"}).
		AssertInvalid("meal", "contactMethod")

	client.AssertDatabaseCount("rsvps", 0)
}

func TestReachingAMemberByPhoneNeedsAValidNumber(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	grace := userWith(t, client, models.User{Name: "grace", Email: new("grace@example.test")}, "create-rsvp")

	client.ActingAs(&grace).PostJSON(rsvpURL(event), map[string]any{"meal": "veg", "contactMethod": "phone"}).
		AssertInvalid("phone")
	client.ActingAs(&grace).PostJSON(rsvpURL(event), map[string]any{"meal": "veg", "contactMethod": "phone", "phone": "call me"}).
		AssertInvalid("phone")
	client.AssertDatabaseCount("rsvps", 0)

	client.ActingAs(&grace).PostJSON(rsvpURL(event), map[string]any{"meal": "veg", "contactMethod": "email"}).
		AssertCreated()
}

func TestAnRsvpKeepsTheMealAndSavesTheAnswersToTheProfile(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	grace := userWith(t, client, models.User{Name: "grace", Email: new("grace@example.test")}, "create-rsvp")

	client.ActingAs(&grace).
		PostJSON(rsvpURL(event), map[string]any{"meal": "non_veg", "contactMethod": "phone", "phone": "+230 5999 0000"}).
		AssertCreated().
		AssertJSONPath("rsvp.meal", "non_veg")

	client.AssertDatabaseHas("rsvps", db.Values{"user_id": grace.ID, "event_id": event.ID, "meal": "non_veg"})
	client.AssertDatabaseHas("users", db.Values{
		"id": grace.ID, "meal_preference": "non_veg", "contact_method": "phone", "phone": "+230 5999 0000",
	})
}

func TestTheMeetupPagePrefillsTheRsvpDialogFromTheProfile(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	ada := userWith(t, client, models.User{
		Name: "ada", Email: new("ada@example.test"), Phone: new("+230 5123 4567"),
		MealPreference: new("veg"), ContactMethod: new("email"),
	}, "create-rsvp")

	client.ActingAs(&ada).Get("/meetup/"+event.Slug).
		AssertOK().
		AssertInertia("meetups/show").
		AssertProp("rsvpDetails", map[string]any{
			"meal": "veg", "contactMethod": "email", "phone": "+230 5123 4567", "email": "ada@example.test",
		})
}

func TestMembersChangeTheirRsvpDetailsUntilRsvpsClose(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	ada := member(t, client, "ada")
	rsvp(t, client, ada, event, "confirmed")

	client.ActingAs(&ada).PatchJSON(rsvpURL(event), map[string]any{"meal": "no_food", "contactMethod": "email"}).
		AssertOK().
		AssertJSONPath("rsvp.meal", "no_food")
	client.AssertDatabaseHas("rsvps", db.Values{"user_id": ada.ID, "meal": "no_food"})
	client.AssertDatabaseHas("users", db.Values{"id": ada.ID, "meal_preference": "no_food", "contact_method": "email"})

	if err := model.Update(client.Context(), &event, db.Values{"accepting_rsvp": false}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&ada).PatchJSON(rsvpURL(event), map[string]any{"meal": "veg", "contactMethod": "email"}).
		AssertForbidden()
	client.AssertDatabaseHas("rsvps", db.Values{"user_id": ada.ID, "meal": "no_food"})
}

func TestTheMeetupPageSaysWhetherTheServerTakesRsvps(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	ada := member(t, client, "ada")
	rsvp(t, client, ada, event, "confirmed")
	client.ActingAs(&ada).Get("/meetup/"+event.Slug).AssertProp("canRsvp", true)

	// On the day itself RSVPs are closed, but a member can still give up the seat.
	today := time.Now().UTC().Truncate(24 * time.Hour)
	if err := model.Update(client.Context(), &event, db.Values{"event_date": today}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&ada).Get("/meetup/"+event.Slug).AssertProp("canRsvp", false)
	client.ActingAs(&ada).DeleteJSON(rsvpURL(event)).AssertOK()
}

func TestChangingRsvpDetailsNeedsAnActiveRsvp(t *testing.T) {
	client := tests.New(t)
	event := createEvent(t, client, models.Event{AcceptingRsvp: true})
	ada := member(t, client, "ada")
	rsvp(t, client, ada, event, "confirmed")
	client.ActingAs(&ada).DeleteJSON(rsvpURL(event)).AssertOK()

	client.ActingAs(&ada).PatchJSON(rsvpURL(event), map[string]any{"meal": "veg", "contactMethod": "email"}).
		AssertNotFound()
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
