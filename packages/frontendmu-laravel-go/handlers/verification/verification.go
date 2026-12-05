// Package verification confirms new members' email addresses, which they need
// before they RSVP. Registration sends the first link.
package verification

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
	"app/seo"
)

func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntended("/")
	}
	seo.Set(r, seo.Input{Title: "Verify your email", Noindex: new(true)})
	return inertia.Render("auth/verify-email", inertia.Props{"email": user.Email})
}

func Resend(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntended("/")
	}
	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("success", "We've sent you a new verification link.")
}

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		return web.RedirectRoute("verification.notice").
			With("error", "That verification link has expired or is invalid. Ask for a new one below.")
	case err != nil:
		return web.Fail(err)
	}
	return auth.RedirectIntended("/").With("success", "Your email is verified. Thanks!")
}
