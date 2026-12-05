package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Users keep the UUID keys they had in the Adonis app, so /speaker/<id> links
// survive the import.
func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("email").Nullable().Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password").Nullable()
		table.RememberToken()
		table.String("google_id").Nullable().Unique()
		table.String("github_username").Nullable().Unique()
		table.String("avatar_url").Nullable()
		table.String("title").Nullable()
		table.Text("bio").Nullable()
		table.String("linkedin_url").Nullable()
		table.String("twitter_url").Nullable()
		table.String("website_url").Nullable()
		table.String("phone").Nullable()
		table.Boolean("featured").Default(false)
		table.Boolean("is_organizer").Default(false)
		table.Boolean("is_community_member").Default(false)
		table.Timestamps()
	})
}
