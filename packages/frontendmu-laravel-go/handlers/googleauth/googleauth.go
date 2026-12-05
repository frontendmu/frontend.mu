// Package googleauth signs members in with Google, as the Adonis Ally flow does.
package googleauth

import (
	"cmp"
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/date"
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

// errUnprovenEmail stops a Google login from claiming an existing account by
// an email address Google doesn't host: such an address may have changed
// owners since Google verified it. Its owner claims the account through a
// password reset instead.
var errUnprovenEmail = errors.New("email not hosted by Google")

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
	if errors.Is(err, errUnprovenEmail) {
		if services.SendsMail(config.From(r)) {
			return backToLogin("An account with this email already exists. Use “Forgot password” to claim it with a link sent to that address.")
		}
		return backToLogin("An account with this email already exists. Ask an organizer to link it to your Google account.")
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
	case err == nil && (user.GoogleID != nil || !googleHosts(profile, email)):
		// Linked to another Google account already (the stable id identifies
		// one, not the email), or an address Google can't vouch for.
		return user, errUnprovenEmail
	case err == nil:
		values := db.Values{"google_id": profile.ID}
		if user.EmailVerifiedAt == nil {
			values["email_verified_at"] = date.Now(ctx)
		}
		if user.AvatarURL == nil && profile.Avatar != "" {
			values["avatar_url"] = profile.Avatar
		}
		if err := model.Update(ctx, &user, values); err != nil {
			return user, err
		}
		hasRole, err := db.Table("role_user").WhereEq("user_id", user.ID).Exists(ctx)
		if err != nil || hasRole {
			return user, err
		}
		return user, models.AttachMemberRole(ctx, &user)
	case !db.IsNotFound(err):
		return user, err
	}

	user = models.User{
		Name:            cmp.Or(profile.Name, strings.Split(email, "@")[0]),
		Email:           &email,
		EmailVerifiedAt: new(date.Now(ctx)),
		GoogleID:        &profile.ID,
	}
	if profile.Avatar != "" {
		user.AvatarURL = &profile.Avatar
	}
	if err := model.Create(ctx, &user); err != nil {
		return user, err
	}
	return user, models.AttachMemberRole(ctx, &user)
}

// googleHosts reports whether Google is authoritative for the address: a
// Gmail address, or one in the Workspace domain the ID token's hd claim names.
// Only then does Google's email_verified prove the person owns it today.
func googleHosts(profile *social.Profile, email string) bool {
	domain := strings.ToLower(email[strings.LastIndex(email, "@")+1:])
	hd, _ := profile.Raw["hd"].(string)
	return domain == "gmail.com" || domain == "googlemail.com" || strings.EqualFold(hd, domain)
}
