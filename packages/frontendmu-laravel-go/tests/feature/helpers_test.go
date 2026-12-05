package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

// createUser saves user; one with an email starts verified, as every member
// who signed up before verification did.
func createUser(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()
	if user.Email != nil && user.EmailVerifiedAt == nil {
		user.EmailVerifiedAt = new(time.Now())
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	return user
}

// userWith creates a user whose only role grants the named permissions.
func userWith(t *testing.T, client *laraveltest.Client, user models.User, permissions ...string) models.User {
	t.Helper()
	ctx := client.Context()
	user = createUser(t, client, user)
	role := models.Role{Name: "role-for-" + user.ID}
	if err := model.Create(ctx, &role); err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, len(permissions))
	for i, name := range permissions {
		permission, err := model.Query[models.Permission]().WhereEq("name", name).First(ctx)
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = permission.ID
	}
	if err := model.Attach(ctx, &role, "permissions", ids...); err != nil {
		t.Fatal(err)
	}
	if err := model.Attach(ctx, &user, "roles", role.ID); err != nil {
		t.Fatal(err)
	}
	return user
}

// createEvent creates a published meetup a month from now.
func createEvent(t *testing.T, client *laraveltest.Client, event models.Event) models.Event {
	t.Helper()
	event.Title = "Meetup"
	event.Slug = "meetup-" + time.Now().Format("150405.000000")
	event.EventDate = time.Now().AddDate(0, 1, 0).UTC().Truncate(24 * time.Hour)
	event.Status = "published"
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}
	return event
}
