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

// Meals answer the RSVP meal question: veg, non-veg or no food.
var Meals = []string{"veg", "non_veg", "no_food"}

// ContactMethods are how organizers reach a member before a meetup: the
// account's email address, or the phone number (WhatsApp).
var ContactMethods = []string{"email", "phone"}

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
	MealPreference    *string
	ContactMethod     *string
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

// AwaitsVerification reports whether the member still has to confirm their
// email address. Accounts without one have nothing to confirm.
func (u *User) AwaitsVerification() bool {
	return u.Email != nil && u.EmailVerifiedAt == nil
}

// MailAddress lets mail.To send to a user. Only users with an email get mail:
// resets find them by it, and verification asks only them (AwaitsVerification).
func (u *User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: *u.Email}
}

var (
	_ auth.Authenticatable = User{}
	_ auth.MustVerifyEmail = User{}
)

func (u User) AuthIdentifier() string { return u.ID }

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}
	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool { return u.EmailVerifiedAt != nil }

func (u User) EmailForVerification() string {
	if u.Email == nil {
		return ""
	}
	return *u.Email
}
