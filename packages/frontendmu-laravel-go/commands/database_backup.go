package commands

import (
	"context"
	"fmt"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
)

// DatabaseBackup writes a consistent copy of the SQLite database while the app
// keeps serving; deploy.sh takes one before each migration.
type DatabaseBackup struct{}

func (*DatabaseBackup) Name() string { return "db:backup" }
func (*DatabaseBackup) Description() string {
	return "Write a consistent copy of the SQLite database to a new file"
}

func (*DatabaseBackup) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "Where to write the copy; must not exist", Required: true}}
}

func (*DatabaseBackup) Run(ctx context.Context, c *console.Console) error {
	file := c.Args[0]
	if _, err := os.Stat(file); err == nil {
		return fmt.Errorf("%s already exists", file)
	}
	if _, err := db.Exec(ctx, "VACUUM INTO ?", file); err != nil {
		return err
	}
	c.Successf("Wrote %s.", file)
	return nil
}
