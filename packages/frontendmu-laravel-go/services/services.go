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
	// Bcrypt makes new password hashes bcrypt (PASSWORD_HASHER=bcrypt) instead
	// of the Adonis scrypt format, and upgrades scrypt hashes at login. Leave it
	// off while a rollback to Adonis, which can't check bcrypt, is possible.
	Bcrypt bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		RsvpPastEvents:  env.Bool("FEATURE_RSVP_PAST_EVENTS", false),
		GoogleLogin:     env.String("GOOGLE_CLIENT_ID", "") != "" && env.String("GOOGLE_CLIENT_SECRET", "") != "",
		ContributorsURL: "https://raw.githubusercontent.com/frontendmu/frontend.mu/main/packages/frontendmu-data/data/contributors.json",
		Bcrypt:          env.String("PASSWORD_HASHER", "scrypt") == "bcrypt",
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
