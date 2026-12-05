// Package users manages accounts and their roles in the back office.
package users

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
	"app/policies"
	"app/rbac"
	"app/transform"
)

func Index(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.ViewUsers()); denied != nil {
		return denied
	}

	roles, err := model.Query[models.Role]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	roleFilter := r.URL.Query().Get("role")
	if !slices.ContainsFunc(roles, func(role models.Role) bool { return role.Name == roleFilter }) {
		roleFilter = "all"
	}
	search := r.URL.Query().Get("search")

	query := model.Query[models.User]().With("roles").OrderByDesc("created_at")
	if roleFilter != "all" {
		query = query.WhereRelationEq("roles", "name", roleFilter)
	}
	if search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereLike("name", pattern, false).
				OrWhereLike("email", pattern, false).
				OrWhereLike("github_username", pattern, false)
		})
	}
	users, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	all, err := model.Query[models.User]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[string]int{"all": all}
	for _, role := range roles {
		n, err := db.Table("user_roles").WhereEq("role_id", role.ID).CountDistinct(r, "user_id")
		if err != nil {
			return web.Fail(err)
		}
		counts[role.Name] = n
	}

	return inertia.Render("admin/users/index", inertia.Props{
		"users":      transform.AdminUsersListed(users),
		"allRoles":   transform.Roles(roles),
		"roleFilter": roleFilter,
		"search":     search,
		"counts":     counts,
	})
}

func Edit(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.EditUser()); denied != nil {
		return denied
	}
	user, err := model.Query[models.User]().
		WhereEq("id", r.PathValue("id")).
		With("roles.permissions", "sessions.event").
		WithQuery("rsvps", func(q *model.Builder[models.Rsvp]) *model.Builder[models.Rsvp] {
			return q.With("event").OrderByDesc("created_at")
		}).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	roles, err := model.Query[models.Role]().With("permissions").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := rbac.Permissions(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/users/edit", inertia.Props{
		"user":     transform.NewAdminUserDetail(&user, permissions),
		"allRoles": transform.RolesWithPermissions(roles),
	})
}

type UserForm struct {
	Name              string  `json:"name"`
	Email             *string `json:"email"`
	RoleIDs           []int64 `json:"roleIds"`
	GithubUsername    *string `json:"githubUsername"`
	Bio               *string `json:"bio"`
	LinkedinURL       *string `json:"linkedinUrl"`
	TwitterURL        *string `json:"twitterUrl"`
	WebsiteURL        *string `json:"websiteUrl"`
	Featured          bool    `json:"featured"`
	IsOrganizer       bool    `json:"isOrganizer"`
	IsCommunityMember bool    `json:"isCommunityMember"`
	Title             *string `json:"title"`
}

func (f *UserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.RoleIDs, rule.Required, rule.Min(1)),
		rule.Field(&f.GithubUsername, rule.Max(100)),
		rule.Field(&f.Bio, rule.Max(2000)),
		rule.Field(&f.LinkedinURL, rule.URL),
		rule.Field(&f.TwitterURL, rule.URL),
		rule.Field(&f.WebsiteURL, rule.URL),
		rule.Field(&f.Title, rule.Max(100)),
	)
}

func Update(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.EditUser()); denied != nil {
		return denied
	}
	current := models.CurrentUser(r)
	user, err := model.FromRoute[models.User](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UserForm]()
	if err != nil {
		return web.Fail(err)
	}

	isSuperadmin, err := rbac.HasRole(r, current.ID, "superadmin")
	if err != nil {
		return web.Fail(err)
	}
	superadmin, err := model.Query[models.Role]().WhereEq("name", "superadmin").First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	grantsSuperadmin := err == nil && slices.Contains(form.RoleIDs, superadmin.ID)
	if user.ID == current.ID && isSuperadmin && err == nil && !grantsSuperadmin {
		return web.Text("You cannot remove superadmin role from yourself.").WithStatus(http.StatusBadRequest)
	}
	if denied := admin.Authorize(r, policies.AssignRoles()); denied != nil {
		return denied
	}
	if grantsSuperadmin && !isSuperadmin {
		return web.Text("Only superadmins can assign the superadmin role.").WithStatus(http.StatusForbidden)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &user, db.Values{
			"name":                form.Name,
			"email":               form.Email,
			"github_username":     form.GithubUsername,
			"bio":                 form.Bio,
			"linkedin_url":        form.LinkedinURL,
			"twitter_url":         form.TwitterURL,
			"website_url":         form.WebsiteURL,
			"featured":            form.Featured,
			"is_organizer":        form.IsOrganizer,
			"is_community_member": form.IsCommunityMember,
			"title":               form.Title,
		})
		if err != nil {
			return err
		}
		links := make(map[int64]db.Values, len(form.RoleIDs))
		for _, id := range form.RoleIDs {
			links[id] = db.Values{"created_at": date.Now(ctx)}
		}
		_, err = model.SyncWith(ctx, &user, "roles", links)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/users").With("success", "User updated successfully!")
}

func Destroy(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.DeleteUser()); denied != nil {
		return denied
	}
	user, err := model.FromRoute[models.User](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if user.ID == models.CurrentUser(r).ID {
		return web.Text("You cannot delete your own account.").WithStatus(http.StatusBadRequest)
	}
	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/users").With("success", "User deleted successfully!")
}
