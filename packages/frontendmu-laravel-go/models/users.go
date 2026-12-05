package models

import (
	"context"

	"go.laravel.com/model"
)

// AttachMemberRole gives a new user the member role (created by the roles
// migration), as registration and Google sign-up do.
func AttachMemberRole(ctx context.Context, user *User) error {
	member, err := model.Query[Role]().WhereEq("name", "member").First(ctx)
	if err != nil {
		return err
	}
	return model.Attach(ctx, user, "roles", member.ID)
}
