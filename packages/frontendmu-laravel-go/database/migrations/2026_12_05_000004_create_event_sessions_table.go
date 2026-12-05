package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createEventSessionsTable creates a meetup's agenda slots (talks, intros,
// breaks...) and the speakers on them. Laravel's own `sessions` table holds
// login sessions, hence event_sessions.
func createEventSessionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "event_sessions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("event_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("description").Nullable()
		table.Integer("order").Nullable()
		table.Enum("kind", "talk", "intro", "sponsored", "break", "photo", "quiz", "other").Default("talk")
		table.ForeignUUID("sponsor_id").Nullable().Constrained().NullOnDelete()
		table.Integer("duration_minutes").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "event_session_user", func(table *schema.Blueprint) {
		table.ForeignUUID("event_session_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.Primary("event_session_id", "user_id")
	})
}
