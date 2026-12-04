// Package models maps the tables the Adonis app's Lucid migrations create.
// While both apps run, Adonis owns the schema, so these structs follow its
// column names and UUID string keys rather than Laravel's defaults.
package models

import (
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

	Sessions []Session    `model:"has_many"`
	Photos   []EventPhoto `model:"has_many"`
	Sponsors []Sponsor    `model:"belongs_to_many,table=event_sponsors,parent_column=event_id,related_column=sponsor_id"`
	Rsvps    []Rsvp       `model:"has_many"`
}

// IsPast reports whether the meetup's date has passed.
func (e *Event) IsPast(now time.Time) bool { return e.EventDate.Before(now) }

// IsCancelled reports a past meetup that never happened: no attendees and no
// sessions. Listings hide these. Needs Sessions loaded.
func (e *Event) IsCancelled(now time.Time) bool {
	return e.IsPast(now) && e.AttendeeCount == 0 && len(e.Sessions) == 0
}

type Session struct {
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
	Speakers []User   `model:"belongs_to_many,table=session_speakers,parent_column=session_id,related_column=speaker_id"`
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

	Events []Event `model:"belongs_to_many,table=event_sponsors,parent_column=sponsor_id,related_column=event_id"`
}

type EventPhoto struct {
	ID         string `db:",uuid"`
	EventID    string
	PhotoURL   string `db:"photo_url"`
	StorageKey *string
	Caption    *string
	Order      *int64
	CreatedAt  time.Time
}

type Rsvp struct {
	ID        string `db:",uuid"`
	UserID    string
	EventID   string
	Status    string
	Notes     *string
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

	Permissions []Permission `model:"belongs_to_many,table=role_permissions"`
}

type Permission struct {
	ID          int64
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   *time.Time
}
