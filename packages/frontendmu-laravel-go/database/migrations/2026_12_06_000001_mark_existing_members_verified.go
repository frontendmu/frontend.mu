package migrations

import (
	"context"

	"go.laravel.com/db"
)

// markExistingMembersVerified trusts the addresses of everyone who signed up
// before registration asked for verification; only new members verify.
func markExistingMembersVerified(ctx context.Context) error {
	_, err := db.Exec(ctx, "update users set email_verified_at = created_at where email is not null and email_verified_at is null")
	return err
}
