package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSponsorsTable(ctx context.Context) error {
	return schema.Create(ctx, "sponsors", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name").Index()
		table.String("website").Nullable()
		table.Text("description").Nullable()
		table.String("logo_url").Nullable()
		table.String("logomark_url").Nullable()
		table.JSON("sponsor_types").Default("[]")
		table.String("logo_bg").Nullable()
		table.Enum("status", "active", "inactive").Default("active").Index()
		table.Timestamps()
	})
}
