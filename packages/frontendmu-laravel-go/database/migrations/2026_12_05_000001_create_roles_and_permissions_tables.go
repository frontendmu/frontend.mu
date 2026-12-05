package migrations

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// permissions lists every permission the policies check, in the order the
// Adonis seeder created them, so imported data and new databases share ids.
var permissions = []struct{ name, description string }{
	{"view-events", "View published events"},
	{"create-event", "Create new events"},
	{"edit-event", "Edit existing events"},
	{"delete-event", "Delete events"},
	{"publish-event", "Publish/unpublish events"},
	{"create-rsvp", "RSVP to events"},
	{"cancel-rsvp", "Cancel own RSVP"},
	{"view-rsvps", "View event RSVP list"},
	{"manage-rsvps", "Manage RSVPs (confirm, waitlist, etc.)"},
	{"view-users", "View user list"},
	{"edit-user", "Edit user profiles"},
	{"delete-user", "Delete users"},
	{"assign-roles", "Assign roles to users"},
	{"view-speakers", "View speaker profiles"},
	{"create-speaker", "Create speaker profiles"},
	{"edit-speaker", "Edit speaker profiles"},
	{"delete-speaker", "Delete speaker profiles"},
	{"view-sessions", "View sessions"},
	{"create-session", "Create sessions"},
	{"edit-session", "Edit sessions"},
	{"delete-session", "Delete sessions"},
	{"view-sponsors", "View sponsors"},
	{"create-sponsor", "Create sponsors"},
	{"edit-sponsor", "Edit sponsors"},
	{"delete-sponsor", "Delete sponsors"},
	{"access-admin", "Access admin dashboard"},
	{"view-analytics", "View analytics and reports"},
	{"manage-settings", "Manage application settings"},
}

// roles grants each role its permissions; nil means all of them.
var roles = []struct {
	name, description string
	permissions       []string
}{
	{"superadmin", "Full system access", nil},
	{"organizer", "Can manage events, speakers, sponsors, and RSVPs", []string{
		"view-events", "create-event", "edit-event", "publish-event", "create-rsvp", "cancel-rsvp",
		"view-rsvps", "manage-rsvps", "view-users", "edit-user", "view-speakers", "create-speaker",
		"edit-speaker", "view-sessions", "create-session", "edit-session", "view-sponsors",
		"create-sponsor", "edit-sponsor", "access-admin", "view-analytics",
	}},
	{"member", "Regular community member who can RSVP to events", []string{
		"view-events", "create-rsvp", "cancel-rsvp", "view-speakers", "view-sessions", "view-sponsors",
	}},
	{"viewer", "Can only view public content", []string{
		"view-events", "view-speakers", "view-sessions", "view-sponsors",
	}},
}

// createRolesAndPermissionsTables creates the RBAC tables and the roles and
// permissions the code depends on, which aren't editable in the app.
func createRolesAndPermissionsTables(ctx context.Context) error {
	err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("description").Nullable()
		table.Timestamps()
	})
	if err == nil {
		err = schema.Create(ctx, "roles", func(table *schema.Blueprint) {
			table.ID()
			table.String("name").Unique()
			table.String("description").Nullable()
			table.Timestamps()
		})
	}
	if err == nil {
		err = schema.Create(ctx, "permission_role", func(table *schema.Blueprint) {
			table.ForeignID("permission_id").Constrained().CascadeOnDelete()
			table.ForeignID("role_id").Constrained().CascadeOnDelete()
			table.Primary("permission_id", "role_id")
		})
	}
	if err == nil {
		err = schema.Create(ctx, "role_user", func(table *schema.Blueprint) {
			table.ForeignID("role_id").Constrained().CascadeOnDelete()
			table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
			table.Primary("role_id", "user_id")
		})
	}
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	for i, p := range permissions {
		if err := db.Table("permissions").Insert(ctx, db.Values{"id": i + 1, "name": p.name, "description": p.description, "created_at": now, "updated_at": now}); err != nil {
			return err
		}
	}
	for i, r := range roles {
		if err := db.Table("roles").Insert(ctx, db.Values{"id": i + 1, "name": r.name, "description": r.description, "created_at": now, "updated_at": now}); err != nil {
			return err
		}
		for j, p := range permissions {
			if r.permissions != nil && !slices.Contains(r.permissions, p.name) {
				continue
			}
			if err := db.Table("permission_role").Insert(ctx, db.Values{"permission_id": j + 1, "role_id": i + 1}); err != nil {
				return err
			}
		}
	}
	return nil
}
