package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

func createUser(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()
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
	links := map[int64]db.Values{}
	for _, name := range permissions {
		permission, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": name}, db.Values{"created_at": time.Now()})
		if err != nil {
			t.Fatal(err)
		}
		links[permission.ID] = db.Values{"created_at": time.Now()}
	}
	if err := model.AttachWith(ctx, &role, "permissions", links); err != nil {
		t.Fatal(err)
	}
	if err := model.AttachWith(ctx, &user, "roles", map[int64]db.Values{role.ID: {"created_at": time.Now()}}); err != nil {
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
