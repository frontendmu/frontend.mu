package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// addRsvpDetails stores what a member answers when RSVPing: the meal on the
// RSVP, so catering counts don't move when the profile changes later, and the
// meal and contact method on the profile, to prefill the next RSVP.
func addRsvpDetails(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("meal_preference").Nullable()
		table.String("contact_method").Nullable()
	})
	if err != nil {
		return err
	}
	return schema.Alter(ctx, "rsvps", func(table *schema.Blueprint) {
		table.String("meal").Nullable()
	})
}
