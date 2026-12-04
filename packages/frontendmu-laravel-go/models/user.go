package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// PhoneRules validate a phone number as the Adonis validators do: 7–20
// characters of digits, spaces, dashes and brackets, an optional leading +,
// and at least five digits.
var PhoneRules = []validation.Rule{
	rule.Min(7),
	rule.Max(20),
	rule.Regex(`^\+?[0-9 \-()]+$`),
	rule.Regex(`[0-9].*[0-9].*[0-9].*[0-9].*[0-9]`),
}

type User struct {
	ID                string `db:",uuid"`
	Name              string
	Email             *string
	GithubUsername    *string
	AvatarURL         *string `db:"avatar_url"`
	Role              string  `db:",default"`
	Password          *string `json:"-"`
	Title             *string
	Bio               *string
	LinkedinURL       *string `db:"linkedin_url"`
	TwitterURL        *string `db:"twitter_url"`
	WebsiteURL        *string `db:"website_url"`
	Phone             *string
	Featured          bool
	IsOrganizer       bool
	IsCommunityMember bool
	GoogleID          *string
	CreatedAt         time.Time
	UpdatedAt         *time.Time

	// The users table has no remember_token column: like the Adonis session
	// guard (useRememberMeTokens: false), nobody is remembered across sessions.
	RememberToken *string `json:"-" db:"-"`

	Sessions []Session `model:"belongs_to_many,table=session_speakers,parent_column=speaker_id,related_column=session_id"`
	Rsvps    []Rsvp    `model:"has_many"`
	Roles    []Role    `model:"belongs_to_many,table=user_roles"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Avatar falls back to the GitHub avatar, as resolveAvatarUrl does in Adonis.
func (u *User) Avatar() *string {
	if u.AvatarURL != nil && *u.AvatarURL != "" {
		return u.AvatarURL
	}
	if u.GithubUsername != nil && *u.GithubUsername != "" {
		url := "https://avatars.githubusercontent.com/" + *u.GithubUsername
		return &url
	}
	return nil
}

// HasPhone reports whether the user has a non-blank phone number.
func (u *User) HasPhone() bool {
	return u.Phone != nil && strings.TrimSpace(*u.Phone) != ""
}
