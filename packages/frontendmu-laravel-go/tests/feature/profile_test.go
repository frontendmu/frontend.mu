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
