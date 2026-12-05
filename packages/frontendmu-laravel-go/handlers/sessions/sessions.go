// Package sessions logs users in with email and password, and out.
package sessions

import (
	"errors"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/passwords"
	"app/seo"
)

func Create(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{})
	return inertia.Render("auth/login", inertia.Props{})
}

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Next     string `json:"next"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// loginLimit allows 5 failed logins a minute for each email and IP address.
var loginLimit = rate.PerMinute(5)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, loginLimit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("login", "Too many login attempts. Please try again in :seconds seconds."))
		}
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err != nil || user.Password == nil || !passwords.Check(form.Password, *user.Password) {
		if err := rate.Hit(r, key, loginLimit); err != nil {
			return web.Fail(err)
		}
		return web.Back().WithError("login", "Invalid credentials")
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}
	if passwords.NeedsRehash(r, form.Password, *user.Password) {
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		if err := model.Update(r, &user, db.Values{"password": hashed}); err != nil {
			return web.Fail(err)
		}
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if next := SafeReturnURL(form.Next, ""); next != "" {
		return web.Redirect(next)
	}
	// Back to the page that sent them to log in, such as a verification link.
	return auth.RedirectIntended("/")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/").With("success", "You have been logged out.")
}

var controlChars = regexp.MustCompile(`[\x00-\x1f\x7f]`)

// SafeReturnURL returns next when it's a same-origin path, or fallback. It
// rejects absolute and protocol-relative URLs, backslash tricks and control
// characters, as lib/safe_return_url.ts does.
func SafeReturnURL(next, fallback string) string {
	if next == "" || len(next) > 2048 || controlChars.MatchString(next) ||
		!strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.HasPrefix(next, `/\`) {
		return fallback
	}
	return next
}
