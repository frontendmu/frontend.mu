// Package migrations owns the schema. Data from the Adonis app arrives once,
// through the adonis:import command; schema changes go here as new migrations.
package migrations

import (
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/session"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: session.CreateTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: cache.CreateTables},
	{Name: "0001_01_01_000003_create_jobs_table", Run: queue.CreateTables},
	{Name: "2026_12_05_000001_create_roles_and_permissions_tables", Run: createRolesAndPermissionsTables},
	{Name: "2026_12_05_000002_create_sponsors_table", Run: createSponsorsTable},
	{Name: "2026_12_05_000003_create_events_table", Run: createEventsTable},
	{Name: "2026_12_05_000004_create_event_sessions_table", Run: createEventSessionsTable},
	{Name: "2026_12_05_000005_create_rsvps_table", Run: createRsvpsTable},
	{Name: "2026_12_06_000001_mark_existing_members_verified", Run: markExistingMembersVerified},
	{Name: "2026_12_06_000002_add_rsvp_details", Run: addRsvpDetails},
}
