package migrations

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// A new Lucid migration in the Adonis app must reach this app too: regenerate
// the baseline from it, or (after cutover) write it as a Go migration instead.
func TestTheBaselineIncludesTheNewestAdonisMigration(t *testing.T) {
	entries, err := os.ReadDir("../../../frontendmu-adonis/database/migrations")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, "database/migrations/"+strings.TrimSuffix(entry.Name(), ".ts"))
	}
	if newest := slices.Max(names); newest != lastAdonisMigration {
		t.Errorf("newest Adonis migration is %s, but the baseline stops at %s", newest, lastAdonisMigration)
	}
}
