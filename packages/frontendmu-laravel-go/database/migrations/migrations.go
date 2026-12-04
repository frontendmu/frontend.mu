// Package migrations owns the schema. The first migration adopts the tables
// the Adonis app's Lucid migrations created; later changes go here as new
// migrations, not in packages/frontendmu-adonis/database/migrations.
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_05_000000_adopt_adonis_schema", Run: adoptAdonisSchema},
}
