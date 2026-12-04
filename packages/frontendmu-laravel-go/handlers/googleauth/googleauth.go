// Package googleauth signs members in with Google, as the Adonis Ally flow does.
package googleauth

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/sessions"
	"app/models"
	"app/services"
)

const returnToKey = "auth.returnTo"

func backToLogin(message string) *web.Response {
	return web.Redirect("/login").With("error", message)
}

func Redirect(r *web.Request) *web.Response {
	if !services.From(r).GoogleLogin {
		return backToLogin("Google sign-in is not available right now.")
	}

	if next := sessions.SafeReturnURL(r.URL.Query().Get("next"), ""); next != "" {
		r.Session().Put(returnToKey, next)
	} else {
		r.Session().Forget(returnToKey)
	}
	return social.Redirect(r, social.Google)
}

// errPasswordAccount stops a Google login from taking over an account that
// has a password: its owner must log in with the password first.
var errPasswordAccount = errors.New("password account")

func Callback(r *web.Request) *web.Response {
	if !services.From(r).GoogleLogin {
		return backToLogin("Google sign-in is not available right now.")
	}

	// A cancelled consent screen comes back without valid state when the
	// session expired meanwhile; report the cancel first, as Ally does.
	if r.URL.Query().Get("error") == "access_denied" {
		return backToLogin("You cancelled the Google login")
	}

	profile, err := social.User(r, social.Google)
	switch {
	case errors.Is(err, social.ErrDenied):
		return backToLogin("You cancelled the Google login")
	case errors.Is(err, social.ErrInvalidState):
		return backToLogin("Request expired. Please try again.")
	case err != nil:
		r.Report(err)
		return backToLogin("Unable to authenticate with Google")
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return backToLogin("Google did not confirm your email address.")
	}

	user, err := db.TransactionValue(r, func(ctx context.Context) (models.User, error) {
		return findOrCreate(ctx, profile, email)
	})
	if errors.Is(err, errPasswordAccount) {
		return backToLogin("An account with this email already exists. Please log in with your password first, then link your Google account from your profile.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	returnTo, _ := r.Session().Pull[string](returnToKey)
	return web.Redirect(sessions.SafeReturnURL(returnTo, "/")).With("success", "Welcome back, "+user.Name+"!")
}

// findOrCreate finds the member by Google id, then links an unclaimed account
// with the same email (like an imported speaker), and otherwise signs them up.
func findOrCreate(ctx context.Context, profile *social.Profile, email string) (models.User, error) {
	user, err := model.Query[models.User]().WhereEq("google_id", profile.ID).First(ctx)
	if !db.IsNotFound(err) {
		return user, err
	}

	user, err = model.Query[models.User]().WhereEq("email", email).First(ctx)
	switch {
	case err == nil && user.Password != nil:
		return user, errPasswordAccount
	case err == nil:
		values := db.Values{"google_id": profile.ID}
		if user.AvatarURL == nil && profile.Avatar != "" {
			values["avatar_url"] = profile.Avatar
		}
		if err := model.Update(ctx, &user, values); err != nil {
			return user, err
		}
		hasRole, err := db.Table("user_roles").WhereEq("user_id", user.ID).Exists(ctx)
		if err != nil || hasRole {
			return user, err
		}
		return user, models.AttachMemberRole(ctx, &user)
	case !db.IsNotFound(err):
		return user, err
	}

	user = models.User{
		Name:     cmp.Or(profile.Name, strings.Split(email, "@")[0]),
		Email:    &email,
		GoogleID: &profile.ID,
		Role:     "member",
	}
	if profile.Avatar != "" {
		user.AvatarURL = &profile.Avatar
	}
	if err := model.Create(ctx, &user); err != nil {
		return user, err
	}
	return user, models.AttachMemberRole(ctx, &user)
}
