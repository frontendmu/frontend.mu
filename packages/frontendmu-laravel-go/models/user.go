package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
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
	EmailVerifiedAt   *time.Time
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

	RememberToken *string `json:"-"`

	Sessions []EventSession `model:"belongs_to_many"`
	Rsvps    []Rsvp         `model:"has_many"`
	Roles    []Role         `model:"belongs_to_many"`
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

// MailAddress lets mail.To send to a user. Password resets, the only mail,
// find users by email, so Email is set.
func (u *User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: *u.Email}
}
