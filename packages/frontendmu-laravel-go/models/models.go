// Package models holds the coders.mu models. Rows imported from the Adonis app
// keep their UUID keys, so the old public URLs still work.
package models

import (
	"cmp"
	"slices"
	"time"

	"go.laravel.com/db"
)

type Event struct {
	ID              string `db:",uuid"`
	Slug            string
	Title           string
	Description     *string
	Location        *string
	Venue           *string
	EventDate       time.Time
	StartTime       *string
	EndTime         *string
	AttendeeCount   int64
	SeatsAvailable  *int64
	AcceptingRsvp   bool
	RsvpClosingDate *time.Time
	RsvpLink        *string
	AlbumName       *string
	CoverImageURL   *string `db:"cover_image_url"`
	ParkingLocation *string
	MapURL          *string `db:"map_url"`
	Status          string
	CreatedAt       time.Time
	UpdatedAt       *time.Time

	Sessions []EventSession `model:"has_many"`
	Photos   []EventPhoto   `model:"has_many"`
	Sponsors []Sponsor      `model:"belongs_to_many"`
	Rsvps    []Rsvp         `model:"has_many"`
}

// IsPast reports whether the meetup's date has passed.
func (e *Event) IsPast(now time.Time) bool { return e.EventDate.Before(now) }

// IsCancelled reports a past meetup that never happened: no attendees and no
// sessions. Listings hide these. Needs Sessions loaded.
func (e *Event) IsCancelled(now time.Time) bool {
	return e.IsPast(now) && e.AttendeeCount == 0 && len(e.Sessions) == 0
}

// An EventSession is one slot on a meetup's agenda: a talk, an intro, a break...
type EventSession struct {
	ID              string `db:",uuid"`
	EventID         string
	Title           string
	Description     *string
	Order           *int64
	Kind            string
	SponsorID       *string
	DurationMinutes *int64
	CreatedAt       time.Time
	UpdatedAt       *time.Time

	Event    *Event   `model:"belongs_to"`
	Sponsor  *Sponsor `model:"belongs_to"`
	Speakers []User   `model:"belongs_to_many"`
}

// SortByMeetup orders a speaker's sessions newest meetup first, then by their
// place in that meetup's agenda. Needs Event loaded.
func SortByMeetup(sessions []EventSession) {
	key := func(s EventSession) (time.Time, int64) {
		var day time.Time
		var order int64
		if s.Event != nil {
			day = s.Event.EventDate
		}
		if s.Order != nil {
			order = *s.Order
		}
		return day, order
	}
	slices.SortFunc(sessions, func(a, b EventSession) int {
		dayA, orderA := key(a)
		dayB, orderB := key(b)
		return cmp.Or(dayB.Compare(dayA), cmp.Compare(orderA, orderB), cmp.Compare(a.ID, b.ID))
	})
}

type Sponsor struct {
	ID           string `db:",uuid"`
	Name         string
	Website      *string
	Description  *string
	LogoURL      *string `db:"logo_url"`
	LogomarkURL  *string `db:"logomark_url"`
	SponsorTypes db.JSON[[]string]
	LogoBg       *string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    *time.Time

	Events []Event `model:"belongs_to_many"`
}

type EventPhoto struct {
	ID         string `db:",uuid"`
	EventID    string
	PhotoURL   string `db:"photo_url"`
	StorageKey *string
	Caption    *string
	Order      *int64
	CreatedAt  time.Time
	UpdatedAt  *time.Time
}

type Rsvp struct {
	ID        string `db:",uuid"`
	UserID    string
	EventID   string
	Status    string
	Notes     *string
	Meal      *string
	CreatedAt time.Time
	UpdatedAt time.Time

	User  *User  `model:"belongs_to"`
	Event *Event `model:"belongs_to"`
}

type Role struct {
	ID          int64
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   *time.Time

	Permissions []Permission `model:"belongs_to_many"`
}

type Permission struct {
	ID          int64
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}
