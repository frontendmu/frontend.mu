// Package rbac reads users' roles and permissions (roles, permissions,
// permission_role, role_user).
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
		Join("role_user", "roles.id", "=", "role_user.role_id").
		WhereEq("role_user.user_id", userID).
		Select("roles.id", "roles.name").
		OrderBy("roles.name").
		Get[Role](ctx)
}

// granted starts a query for the permissions the user's roles grant.
func granted(userID string) *db.Query {
	return db.Table("permissions").
		Join("permission_role", "permissions.id", "=", "permission_role.permission_id").
		Join("role_user", "role_user.role_id", "=", "permission_role.role_id").
		WhereEq("role_user.user_id", userID)
}

// Can reports whether any of the user's roles grants the permission.
func Can(ctx context.Context, userID, permission string) (bool, error) {
	return granted(userID).WhereEq("permissions.name", permission).Exists(ctx)
}

// Permissions lists the names of every permission the user's roles grant.
func Permissions(ctx context.Context, userID string) ([]string, error) {
	return granted(userID).Distinct().OrderBy("permissions.id").Pluck[string](ctx, "permissions.name")
}

// HasRole reports whether the user has the named role.
func HasRole(ctx context.Context, userID, role string) (bool, error) {
	return db.Table("role_user").
		Join("roles", "roles.id", "=", "role_user.role_id").
		WhereEq("role_user.user_id", userID).
		WhereEq("roles.name", role).
		Exists(ctx)
}
