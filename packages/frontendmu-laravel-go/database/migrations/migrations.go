// Package migrations is empty while the Adonis app owns the schema: its Lucid
// migrations (packages/frontendmu-adonis/database/migrations) create every
// table this app reads. At cutover, a baseline migration replaces them.
package migrations

import "go.laravel.com/db"

var All = []db.Migration{}
