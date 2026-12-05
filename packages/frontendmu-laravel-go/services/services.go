package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// RsvpPastEvents lets members RSVP to meetups that already happened
	// (FEATURE_RSVP_PAST_EVENTS), for testing.
	RsvpPastEvents bool
	// GoogleLogin is on when GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET are set.
	GoogleLogin bool
	// ContributorsURL serves the team page's contributor list in production;
	// other environments read database/data/contributors.json.
	ContributorsURL string
	// TurnstileSiteKey and TurnstileSecret put a Cloudflare Turnstile check on
	// the forms that send email (TURNSTILE_SITE_KEY, TURNSTILE_SECRET_KEY).
	// Without a secret, as in development and tests, every form passes.
	TurnstileSiteKey string
	TurnstileSecret  string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		RsvpPastEvents:   env.Bool("FEATURE_RSVP_PAST_EVENTS", false),
		GoogleLogin:      env.String("GOOGLE_CLIENT_ID", "") != "" && env.String("GOOGLE_CLIENT_SECRET", "") != "",
		ContributorsURL:  "https://raw.githubusercontent.com/frontendmu/frontend.mu/main/packages/frontendmu-data/data/contributors.json",
		TurnstileSiteKey: env.String("TURNSTILE_SITE_KEY", ""),
		TurnstileSecret:  env.String("TURNSTILE_SECRET_KEY", ""),
	}
}

// SendsMail reports whether the app sends email, so it can offer password
// resets and ask new members to verify their address: outside production
// always, and in production once MAIL_MAILER sends real mail rather than
// writing it to the log.
func SendsMail(cfg *config.Config) bool {
	return cfg.App.Env != config.Production || cfg.Mail.Mailer != "log"
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
