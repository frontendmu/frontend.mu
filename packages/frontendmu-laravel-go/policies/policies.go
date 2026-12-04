// Package policies holds the abilities the Adonis bouncer policies and
// abilities define (app/policies, app/abilities). Each one checks an RBAC
// permission of the signed-in user.
package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
	"app/rbac"
)

func permission(name string) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		allowed, err := rbac.Can(ctx, user.ID, name)
		if err != nil {
			return err
		}
		return auth.Allow(allowed)
	}
}

// AccessAdmin is the viewAny ability of the event, speaker, sponsor and user policies.
func AccessAdmin() auth.Ability[models.User] { return permission("access-admin") }

func CreateEvent() auth.Ability[models.User] { return permission("create-event") }
func EditEvent() auth.Ability[models.User]   { return permission("edit-event") }
func DeleteEvent() auth.Ability[models.User] { return permission("delete-event") }

func CreateSpeaker() auth.Ability[models.User] { return permission("create-speaker") }
func EditSpeaker() auth.Ability[models.User]   { return permission("edit-speaker") }
func DeleteSpeaker() auth.Ability[models.User] { return permission("delete-speaker") }
