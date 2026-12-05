// Package registrations signs visitors up with email and password.
package registrations

import (
	"context"
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sessions"
	"app/models"
	"app/seo"
	"app/services"
	"app/turnstile"
)

func Create(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{})
	return inertia.Render("auth/register", inertia.Props{})
}

type Register struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Next            string `json:"next"`
	Turnstile       string `json:"cf-turnstile-response"`
}

func (f *Register) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		// hash.Password: bcrypt reads only 72 bytes (Adonis allowed 128 characters).
		rule.Field(&f.Password, rule.Required, rule.Min(8), rule.Max(128), hash.Password),
		rule.Field(&f.ConfirmPassword, rule.Required, rule.Same(&f.Password)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Register]()
	if err != nil {
		return web.Fail(err)
	}
	if passed, err := turnstile.Passed(r, form.Turnstile, "register"); err != nil || !passed {
		if err != nil {
			r.Report(err)
		}
		return web.Back().WithError("form", turnstile.Failed)
	}

	taken, err := model.Query[models.User]().WhereEq("email", form.Email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		// Adonis flashes this too, but its Inertia middleware never shares it.
		return web.Back().WithError("email", "Unable to create account. Please try a different email or log in.")
	}

	user, err := create(r, form)
	if err != nil {
		slog.ErrorContext(r, "registration failed", "error", err)
		return web.Back().WithError("form", "Registration failed. Please try again later.")
	}
	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	next := web.Redirect(sessions.SafeReturnURL(form.Next, "/"))
	if !services.SendsMail(config.From(r)) {
		return next.With("success", "Account created successfully!")
	}
	// The account works already; a failed send leaves the resend button.
	if err := auth.SendVerificationLink(r, &user); err != nil {
		r.Report(err)
	}
	return next.With("success", "Account created successfully! Check your inbox to verify your email.")
}

func create(r *web.Request, form Register) (models.User, error) {
	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return models.User{}, err
	}
	return db.TransactionValue(r, func(ctx context.Context) (models.User, error) {
		user := models.User{Name: form.Name, Email: &form.Email, Password: &hashed}
		if err := model.Create(ctx, &user); err != nil {
			return user, err
		}
		return user, models.AttachMemberRole(ctx, &user)
	})
}
