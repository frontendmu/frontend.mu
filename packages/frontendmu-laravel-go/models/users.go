package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Users is how auth finds and updates users. The users table has no
// remember_token column (the Adonis session guard never remembers anyone), so
// there's no remember token to rotate on logout.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) UpdateRememberToken(context.Context, *User, string) error { return nil }

// AttachMemberRole gives a new user the member role, as registration and
// Google sign-up do in Adonis.
func AttachMemberRole(ctx context.Context, user *User) error {
	member, err := model.Query[Role]().WhereEq("name", "member").First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return model.AttachWith(ctx, user, "roles", map[int64]db.Values{member.ID: {"created_at": date.Now(ctx)}})
}
