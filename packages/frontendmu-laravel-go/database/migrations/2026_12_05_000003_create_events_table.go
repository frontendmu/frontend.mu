package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createEventsTable creates the meetups, with their sponsors and photos.
func createEventsTable(ctx context.Context) error {
	err := schema.Create(ctx, "events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("slug").Unique()
		table.String("title").Index()
		table.Text("description").Nullable()
		table.String("location").Nullable()
		table.String("venue").Nullable()
		table.DateTime("event_date").Index()
		table.Time("start_time").Nullable()
		table.Time("end_time").Nullable()
		// Headcounts of meetups from before RSVPs were tracked here.
		table.Integer("attendee_count").Default(0)
		table.Integer("seats_available").Nullable()
		table.Boolean("accepting_rsvp").Default(false)
		table.DateTime("rsvp_closing_date").Nullable()
		table.String("rsvp_link").Nullable()
		table.String("album_name").Nullable()
		table.String("cover_image_url").Nullable()
		table.String("parking_location").Nullable()
		table.String("map_url").Nullable()
		table.Enum("status", "published", "draft", "cancelled").Default("draft").Index()
		table.Timestamps()
	})
	if err == nil {
		err = schema.Create(ctx, "event_sponsor", func(table *schema.Blueprint) {
			table.ForeignUUID("event_id").Constrained().CascadeOnDelete()
			table.ForeignUUID("sponsor_id").Constrained().CascadeOnDelete()
			table.Primary("event_id", "sponsor_id")
		})
	}
	if err == nil {
		err = schema.Create(ctx, "event_photos", func(table *schema.Blueprint) {
			table.UUID("id").Primary()
			table.ForeignUUID("event_id").Constrained().CascadeOnDelete()
			table.String("photo_url")
			// The key on the uploads disk, when this app stored the file.
			table.String("storage_key").Nullable()
			table.Text("caption").Nullable()
			table.Integer("order").Nullable()
			table.Timestamps()
		})
	}
	return err
}
