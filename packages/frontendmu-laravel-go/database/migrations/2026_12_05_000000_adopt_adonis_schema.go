package migrations

import (
	"context"
	_ "embed"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

//go:embed 2026_12_05_000000_adopt_adonis_schema.sql
var adonisSchema string

// lastAdonisMigration is the newest Lucid migration the baseline includes.
const lastAdonisMigration = "database/migrations/1777600000000_add_storage_key_to_event_photos"

// adoptAdonisSchema creates the tables the Adonis app's migrations created. On
// a new database it builds the whole schema. On the live Adonis database every
// table already exists, so it only checks that Adonis hasn't migrated past the
// baseline: a newer Lucid migration means this file must be regenerated first.
func adoptAdonisSchema(ctx context.Context) error {
	adonis, err := schema.HasTable(ctx, "adonis_schema")
	if err != nil {
		return err
	}
	if adonis {
		last, err := db.Table("adonis_schema").OrderByDesc("name").Value[string](ctx, "name")
		if err != nil {
			return err
		}
		if last != lastAdonisMigration {
			return fmt.Errorf("the Adonis database's newest migration is %q, but the baseline stops at %q: regenerate %s from it", last, lastAdonisMigration, "2026_12_05_000000_adopt_adonis_schema.sql")
		}
	}

	for _, statement := range strings.Split(adonisSchema, ";\n") {
		if strings.TrimSpace(statement) == "" {
			continue
		}
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
