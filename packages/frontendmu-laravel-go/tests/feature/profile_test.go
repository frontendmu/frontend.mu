package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/tests"
)

func TestTheProfileSavesTheRsvpAnswers(t *testing.T) {
	client := tests.New(t)
	ada := createUser(t, client, models.User{Name: "Ada", Email: new("ada@example.test")})

	client.ActingAs(&ada).
		Put("/profile", url.Values{"name": {"Ada"}, "contactMethod": {"phone"}, "mealPreference": {"veg"}}).
		AssertInvalid("phone")
	client.ActingAs(&ada).
		Put("/profile", url.Values{"name": {"Ada"}, "mealPreference": {"pizza"}}).
		AssertInvalid("mealPreference")

	client.ActingAs(&ada).
		Put("/profile", url.Values{
			"name": {"Ada"}, "contactMethod": {"phone"}, "phone": {"+230 5123 4567"}, "mealPreference": {"non_veg"},
		}).
		AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{
		"id": ada.ID, "contact_method": "phone", "phone": "+230 5123 4567", "meal_preference": "non_veg",
	})
}

func TestTheProfileKeepsTheFieldsTheFormLeavesOut(t *testing.T) {
	client := tests.New(t)
	ada := createUser(t, client, models.User{
		Name: "Ada", Email: new("ada@example.test"), Bio: new("Old bio"),
		Phone: new("+230 5123 4567"), MealPreference: new("veg"), ContactMethod: new("phone"),
	})

	client.ActingAs(&ada).Put("/profile", url.Values{"bio": {"New bio"}}).AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{
		"id": ada.ID, "name": "Ada", "bio": "New bio",
		"phone": "+230 5123 4567", "meal_preference": "veg", "contact_method": "phone",
	})

	// A blank still clears a field, except the number organizers were told to use.
	client.ActingAs(&ada).Put("/profile", url.Values{"phone": {""}}).AssertInvalid("phone")
	client.ActingAs(&ada).
		Put("/profile", url.Values{"phone": {""}, "contactMethod": {"email"}, "bio": {""}}).
		AssertRedirect("/profile")
	client.AssertDatabaseHas("users", db.Values{"id": ada.ID, "phone": nil, "bio": nil, "contact_method": "email"})
}
