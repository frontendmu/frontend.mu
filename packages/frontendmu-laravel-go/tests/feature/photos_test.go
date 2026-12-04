package feature_test

import (
	"bytes"
	"encoding/base64"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/media"
	"app/models"
	"app/tests"
)

// A 1×1 PNG.
var png, _ = base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==")

// photoEditor returns a client acting as a user allowed to edit meetups, and a
// meetup to add photos to.
func photoEditor(t *testing.T) (*laraveltest.Client, models.Event) {
	client := tests.New(t, laraveltest.FakeDisk(media.Disk))
	ctx := client.Context()
	now := "2026-01-01 00:00:00"

	user := createUser(t, client, models.User{Name: "Editor", Email: new("editor@example.test"), Role: "member"})
	event := models.Event{Title: "Meetup", Slug: "2027-january", EventDate: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), Status: "published"}
	if err := model.Create(ctx, &event); err != nil {
		t.Fatal(err)
	}
	for _, step := range []func() error{
		func() error {
			return db.Table("roles").Insert(ctx, db.Values{"id": 1, "name": "organizer", "created_at": now})
		},
		func() error {
			return db.Table("permissions").Insert(ctx, db.Values{"id": 1, "name": "edit-event", "created_at": now})
		},
		func() error {
			return db.Table("role_permissions").Insert(ctx, db.Values{"role_id": 1, "permission_id": 1, "created_at": now})
		},
		func() error {
			return db.Table("user_roles").Insert(ctx, db.Values{"user_id": user.ID, "role_id": 1, "created_at": now})
		},
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	return client.ActingAs(&user), event
}

func TestPhotoUploadsAreCheckedBeforeTheyAreRegistered(t *testing.T) {
	tooLarge := append(bytes.Clone(png), make([]byte, 10*1024*1024)...)

	for _, upload := range []struct {
		name     string
		contents []byte
		problem  string
	}{
		{"text named .png", []byte("<script>alert(1)</script>"), "Unsupported file type"},
		{"PNG over 10 MB", tooLarge, "File exceeds 10 MB"},
	} {
		t.Run(upload.name, func(t *testing.T) {
			client, event := photoEditor(t)
			key := "events/" + event.ID + "/upload.png"
			if err := storage.Use(media.Disk).Put(client.Context(), key, upload.contents); err != nil {
				t.Fatal(err)
			}

			client.PostJSON("/admin/events/"+event.ID+"/photos", map[string]any{"key": key}).
				AssertBadRequest().
				AssertJSONPath("error", upload.problem)

			client.Disk(media.Disk).AssertMissing(key)
			client.AssertDatabaseMissing("event_photos", db.Values{"storage_key": key})
		})
	}
}

func TestAnUploadedPhotoIsRegistered(t *testing.T) {
	client, event := photoEditor(t)
	key := "events/" + event.ID + "/upload.png"
	if err := storage.Use(media.Disk).Put(client.Context(), key, png); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/admin/events/"+event.ID+"/photos", map[string]any{"key": key}).
		AssertCreated().
		AssertJSONPath("photo.photoUrl", "/uploads/"+key).
		AssertJSONPath("photo.order", 0)

	client.Disk(media.Disk).AssertExists(key)
}
