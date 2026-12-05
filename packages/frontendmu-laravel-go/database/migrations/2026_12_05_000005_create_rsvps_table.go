package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRsvpsTable(ctx context.Context) error {
	return schema.Create(ctx, "rsvps", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("event_id").Constrained().CascadeOnDelete()
		table.Enum("status", "confirmed", "waitlist", "cancelled").Default("confirmed")
		table.Text("notes").Nullable()
		table.Timestamps()
		table.Unique("user_id", "event_id")
	})
}
