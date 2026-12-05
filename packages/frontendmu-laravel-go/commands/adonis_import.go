package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// lastAdonisMigration is the newest Lucid migration whose schema this import
// knows how to read.
const lastAdonisMigration = "database/migrations/1777600000000_add_storage_key_to_event_photos"

// AdonisImport copies the Adonis app's data into this app's freshly migrated
// database, once, at the switch-over. It reads the database that
// ADONIS_DATABASE_URL names and writes everything in one transaction.
type AdonisImport struct{}

func (*AdonisImport) Name() string { return "adonis:import" }
func (*AdonisImport) Description() string {
	return "Copy users, roles, meetups, sessions, sponsors, photos and RSVPs from the Adonis database"
}

func (*AdonisImport) Run(ctx context.Context, c *console.Console) error {
	src := db.Connection(ctx, "adonis")
	last, err := db.Table("adonis_schema").OrderByDesc("name").Value[string](src, "name")
	if err != nil {
		return fmt.Errorf("reading the Adonis database (ADONIS_DATABASE_URL): %w", err)
	}
	if last != lastAdonisMigration {
		return fmt.Errorf("the Adonis database's newest migration is %q; this import reads the schema as of %q", last, lastAdonisMigration)
	}
	users, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return err
	}
	if users > 0 {
		return errors.New("this database already has users: import into a freshly migrated one (migrate:fresh)")
	}
	counts, err := db.TransactionValue(ctx, func(ctx context.Context) ([]string, error) {
		var counts []string
		for _, step := range importSteps {
			n, err := step.run(ctx, src)
			if err != nil {
				return nil, fmt.Errorf("importing %s: %w", step.name, err)
			}
			counts = append(counts, fmt.Sprintf("%d %s", n, step.name))
		}
		return counts, nil
	})
	if err != nil {
		return err
	}
	for _, line := range counts {
		c.Info(line)
	}
	c.Success("The Adonis data is imported.")
	return nil
}

// importSteps run in foreign-key order. Rows keep their ids and timestamps,
// and go in in the source's rowid order, so lists without an explicit order
// read back the same.
var importSteps = []struct {
	name string
	run  func(ctx, src context.Context) (int, error)
}{
	{"users", copyRows(func(u adonisUser) (string, db.Values) {
		// Adonis members never verified their address; their accounts are
		// trusted as they are, so they start verified.
		var verifiedAt *time.Time
		if u.Email != nil {
			verifiedAt = &u.CreatedAt
		}
		return "users", db.Values{
			"id": u.ID, "name": u.Name, "email": u.Email, "email_verified_at": verifiedAt, "password": u.Password,
			"google_id": u.GoogleID, "github_username": u.GithubUsername, "avatar_url": u.AvatarURL, "title": u.Title,
			"bio": u.Bio, "linkedin_url": u.LinkedinURL, "twitter_url": u.TwitterURL, "website_url": u.WebsiteURL,
			"phone": u.Phone, "featured": u.Featured, "is_organizer": u.IsOrganizer,
			"is_community_member": u.IsCommunityMember, "created_at": u.CreatedAt, "updated_at": u.UpdatedAt,
		}
	})},
	{"role assignments", importRoles},
	{"sponsors", copyRows(func(s adonisSponsor) (string, db.Values) {
		return "sponsors", db.Values{
			"id": s.ID, "name": s.Name, "website": s.Website, "description": s.Description, "logo_url": s.LogoURL,
			"logomark_url": s.LogomarkURL, "sponsor_types": s.SponsorTypes, "logo_bg": s.LogoBg, "status": s.Status,
			"created_at": s.CreatedAt, "updated_at": s.UpdatedAt,
		}
	})},
	{"meetups", copyRows(func(e adonisEvent) (string, db.Values) {
		return "events", db.Values{
			"id": e.ID, "slug": e.Slug, "title": e.Title, "description": e.Description, "location": e.Location,
			"venue": e.Venue, "event_date": e.EventDate, "start_time": e.StartTime, "end_time": e.EndTime,
			"attendee_count": e.AttendeeCount, "seats_available": e.SeatsAvailable, "accepting_rsvp": e.AcceptingRsvp,
			"rsvp_closing_date": e.RsvpClosingDate, "rsvp_link": e.RsvpLink, "album_name": e.AlbumName,
			"cover_image_url": e.CoverImageURL, "parking_location": e.ParkingLocation, "map_url": e.MapURL,
			"status": e.Status, "created_at": e.CreatedAt, "updated_at": e.UpdatedAt,
		}
	})},
	{"meetup sponsors", copyRows(func(l adonisEventSponsor) (string, db.Values) {
		return "event_sponsor", db.Values{"event_id": l.EventID, "sponsor_id": l.SponsorID}
	})},
	{"sessions", copyRows(func(s adonisSession) (string, db.Values) {
		return "event_sessions", db.Values{
			"id": s.ID, "event_id": s.EventID, "title": s.Title, "description": s.Description, "order": s.Order,
			"kind": s.Kind, "sponsor_id": s.SponsorID, "duration_minutes": s.DurationMinutes,
			"created_at": s.CreatedAt, "updated_at": s.UpdatedAt,
		}
	})},
	{"session speakers", copyRows(func(l adonisSessionSpeaker) (string, db.Values) {
		return "event_session_user", db.Values{"event_session_id": l.SessionID, "user_id": l.SpeakerID}
	})},
	{"photos", copyRows(func(p adonisPhoto) (string, db.Values) {
		return "event_photos", db.Values{
			"id": p.ID, "event_id": p.EventID, "photo_url": p.PhotoURL, "storage_key": p.StorageKey,
			"caption": p.Caption, "order": p.Order, "created_at": p.CreatedAt, "updated_at": p.CreatedAt,
		}
	})},
	{"RSVPs", copyRows(func(r adonisRsvp) (string, db.Values) {
		return "rsvps", db.Values{
			"id": r.ID, "user_id": r.UserID, "event_id": r.EventID, "status": r.Status, "notes": r.Notes,
			"created_at": r.CreatedAt, "updated_at": r.UpdatedAt,
		}
	})},
}

// A sourced row knows the Adonis table it comes from.
type sourced interface{ adonisTable() string }

// copyRows reads every row of T's Adonis table and writes what convert makes
// of it, 500 rows per insert.
func copyRows[T sourced](convert func(T) (string, db.Values)) func(ctx, src context.Context) (int, error) {
	return func(ctx, src context.Context) (int, error) {
		var zero T
		rows, err := db.Table(zero.adonisTable()).OrderBy("rowid").Get[T](src)
		if err != nil {
			return 0, err
		}
		for start := 0; start < len(rows); start += 500 {
			batch := rows[start:min(start+500, len(rows))]
			values := make([]db.Values, len(batch))
			var table string
			for i, row := range batch {
				table, values[i] = convert(row)
			}
			if err := db.Table(table).Insert(ctx, values...); err != nil {
				return 0, err
			}
		}
		return len(rows), nil
	}
}

// importRoles links users to this app's roles by name: the roles migration
// owns the roles and permissions, so only the assignments come across.
func importRoles(ctx, src context.Context) (int, error) {
	type assignment struct {
		UserID string
		Name   string
	}
	assignments, err := db.Table("user_roles").
		Join("roles", "roles.id", "=", "user_roles.role_id").
		Select("user_roles.user_id", "roles.name").
		OrderBy("user_roles.id").
		Get[assignment](src)
	if err != nil {
		return 0, err
	}
	roles, err := model.Query[models.Role]().Get(ctx)
	if err != nil {
		return 0, err
	}
	ids := map[string]int64{}
	for _, role := range roles {
		ids[role.Name] = role.ID
	}
	for _, a := range assignments {
		id, ok := ids[a.Name]
		if !ok {
			return 0, fmt.Errorf("the Adonis role %q has no counterpart here", a.Name)
		}
		if err := db.Table("role_user").Insert(ctx, db.Values{"role_id": id, "user_id": a.UserID}); err != nil {
			return 0, err
		}
	}
	return len(assignments), nil
}

type adonisUser struct {
	ID                string
	Name              string
	Email             *string
	Password          *string
	GoogleID          *string `db:"google_id"`
	GithubUsername    *string `db:"github_username"`
	AvatarURL         *string `db:"avatar_url"`
	Title             *string
	Bio               *string
	LinkedinURL       *string `db:"linkedin_url"`
	TwitterURL        *string `db:"twitter_url"`
	WebsiteURL        *string `db:"website_url"`
	Phone             *string
	Featured          bool
	IsOrganizer       bool
	IsCommunityMember bool
	CreatedAt         time.Time
	UpdatedAt         *time.Time
}

type adonisSponsor struct {
	ID           string
	Name         string
	Website      *string
	Description  *string
	LogoURL      *string `db:"logo_url"`
	LogomarkURL  *string `db:"logomark_url"`
	SponsorTypes string
	LogoBg       *string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    *time.Time
}

type adonisEvent struct {
	ID              string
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
}

type adonisEventSponsor struct {
	EventID   string
	SponsorID string
}

type adonisSession struct {
	ID              string
	EventID         string
	Title           string
	Description     *string
	Order           *int64
	Kind            string
	SponsorID       *string
	DurationMinutes *int64
	CreatedAt       time.Time
	UpdatedAt       *time.Time
}

type adonisSessionSpeaker struct {
	SessionID string
	SpeakerID string
}

type adonisPhoto struct {
	ID         string
	EventID    string
	PhotoURL   string `db:"photo_url"`
	StorageKey *string
	Caption    *string
	Order      *int64
	CreatedAt  time.Time
}

type adonisRsvp struct {
	ID        string
	UserID    string
	EventID   string
	Status    string
	Notes     *string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (adonisUser) adonisTable() string           { return "users" }
func (adonisSponsor) adonisTable() string        { return "sponsors" }
func (adonisEvent) adonisTable() string          { return "events" }
func (adonisEventSponsor) adonisTable() string   { return "event_sponsors" }
func (adonisSession) adonisTable() string        { return "sessions" }
func (adonisSessionSpeaker) adonisTable() string { return "session_speakers" }
func (adonisPhoto) adonisTable() string          { return "event_photos" }
func (adonisRsvp) adonisTable() string           { return "rsvps" }
