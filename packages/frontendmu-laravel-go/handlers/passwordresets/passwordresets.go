// Package passwordresets lets people who forgot their password, or who only
// had a password on the Adonis site, set a new one from an emailed link.
package passwordresets

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/seo"
	"app/turnstile"
)

type ForgotPassword struct {
	Email     string `json:"email"`
	Turnstile string `json:"cf-turnstile-response"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

func ShowForgotPassword(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{Title: "Forgot password", Noindex: new(true)})
	return inertia.Render("auth/forgot-password", inertia.Props{})
}

// SendResetLink queues the reset email. The answer is the same whether or
// not the email has an account.
func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}
	if passed, err := turnstile.Passed(r, form.Turnstile, "forgot-password"); err != nil || !passed {
		if err != nil {
			r.Report(err)
		}
		return web.Back().WithError("form", turnstile.Failed)
	}
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("success", "If that email has an account, we've sent it a reset link.")
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

// ShowResetPassword opens the link from the email; an expired or spent link
// says so before the form is filled in.
func ShowResetPassword(r *web.Request) *web.Response {
	token, email := r.PathValue("token"), r.URL.Query().Get("email")
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	seo.Set(r, seo.Input{Title: "Reset password", Noindex: new(true)})
	return inertia.Render("auth/reset-password", inertia.Props{
		"token":   token,
		"email":   email,
		"expired": user == nil,
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	// The link reached the inbox, which proves the address. The new password
	// is saved already, so a failure here doesn't undo the reset.
	if user.EmailVerifiedAt == nil {
		if err := model.Update(r, user, db.Values{"email_verified_at": date.Now(r)}); err != nil {
			r.Report(err)
		}
	}
	return web.RedirectRoute("login").With("success", "Your password has been reset. Sign in with it.")
}
