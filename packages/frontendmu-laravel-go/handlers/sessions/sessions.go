// Package sessions logs users in with email and password, and out.
package sessions

import (
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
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

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err != nil || user.Password == nil || !passwords.Check(form.Password, *user.Password) {
		return web.Back().WithError("login", "Invalid credentials")
	}
	if passwords.NeedsRehash(r, form.Password, *user.Password) {
		hashed, err := passwords.Make(r, form.Password)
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
	return web.Redirect(SafeReturnURL(form.Next, "/"))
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
