// Package rbac reads the roles and permissions that the Adonis RBAC seeder
// creates (roles, permissions, role_permissions, user_roles).
package rbac

import (
	"context"

	"go.laravel.com/db"
)

// Role is a user's role as pages receive it.
type Role struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Roles returns the user's roles, ordered by name.
func Roles(ctx context.Context, userID string) ([]Role, error) {
	return db.Table("roles").
		Join("user_roles", "roles.id", "=", "user_roles.role_id").
		WhereEq("user_roles.user_id", userID).
		Select("roles.id", "roles.name").
		OrderBy("roles.name").
		Get[Role](ctx)
}

// Can reports whether any of the user's roles grants the permission.
func Can(ctx context.Context, userID, permission string) (bool, error) {
	return db.Table("permissions").
		Join("role_permissions", "permissions.id", "=", "role_permissions.permission_id").
		Join("user_roles", "user_roles.role_id", "=", "role_permissions.role_id").
		WhereEq("user_roles.user_id", userID).
		WhereEq("permissions.name", permission).
		Exists(ctx)
}
