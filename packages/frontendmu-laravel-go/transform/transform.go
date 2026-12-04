// Package transform builds the JSON shapes the shared Vue pages read. Each
// function mirrors a transformer variant in the Adonis app (app/transformers),
// field for field, so both backends send identical props.
package transform

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"app/models"
)

// ISOTime formats like Luxon's DateTime#toISO in the UTC system zone.
func ISOTime(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000-07:00")
}

// ISODate formats like Luxon's DateTime#toISODate.
func ISODate(t time.Time) string {
	return t.UTC().Format("2006-01-02")
}

// ShortDate formats like Luxon's toFormat('dd MMM yyyy').
func ShortDate(t time.Time) string {
	return t.UTC().Format("02 Jan 2006")
}

func isoTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	return new(ISOTime(*t))
}

func isoDatePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	return new(ISODate(*t))
}

// Thumbnail proxies public HTTPS images through weserv; anything else (like a
// local /uploads path) is returned as is.
func Thumbnail(photoURL string, width int) string {
	if !strings.HasPrefix(photoURL, "https://") {
		return photoURL
	}
	return "https://images.weserv.nl/?url=" + encodeURIComponent(photoURL) + "&w=" + strconv.Itoa(width) + "&output=webp"
}

// encodeURIComponent escapes like JavaScript's function of the same name.
func encodeURIComponent(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("-_.!~*'()", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

type SpeakerSummary struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	GithubUsername *string `json:"githubUsername"`
	AvatarURL      *string `json:"avatarUrl"`
	Featured       bool    `json:"featured"`
}

type Speaker struct {
	SpeakerSummary `json:",inline"`
	Bio            *string `json:"bio"`
	LinkedinURL    *string `json:"linkedinUrl"`
	TwitterURL     *string `json:"twitterUrl"`
	WebsiteURL     *string `json:"websiteUrl"`
}

func NewSpeakerSummary(u *models.User) SpeakerSummary {
	return SpeakerSummary{
		ID:             u.ID,
		Name:           u.Name,
		GithubUsername: u.GithubUsername,
		AvatarURL:      u.Avatar(),
		Featured:       u.Featured,
	}
}

func NewSpeaker(u *models.User) Speaker {
	return Speaker{
		SpeakerSummary: NewSpeakerSummary(u),
		Bio:            u.Bio,
		LinkedinURL:    u.LinkedinURL,
		TwitterURL:     u.TwitterURL,
		WebsiteURL:     u.WebsiteURL,
	}
}

func Speakers(users []models.User) []Speaker {
	out := make([]Speaker, len(users))
	for i := range users {
		out[i] = NewSpeaker(&users[i])
	}
	return out
}

type SponsorSummary struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Website      *string  `json:"website"`
	LogoURL      *string  `json:"logoUrl"`
	SponsorTypes []string `json:"sponsorTypes"`
	LogoBg       *string  `json:"logoBg"`
	Status       string   `json:"status"`
}

type Sponsor struct {
	SponsorSummary `json:",inline"`
	Description    *string `json:"description"`
	LogomarkURL    *string `json:"logomarkUrl"`
}

func NewSponsorSummary(s *models.Sponsor) SponsorSummary {
	types := s.SponsorTypes.V
	if types == nil {
		types = []string{}
	}
	return SponsorSummary{
		ID:           s.ID,
		Name:         s.Name,
		Website:      s.Website,
		LogoURL:      s.LogoURL,
		SponsorTypes: types,
		LogoBg:       s.LogoBg,
		Status:       s.Status,
	}
}

func NewSponsor(s *models.Sponsor) Sponsor {
	return Sponsor{SponsorSummary: NewSponsorSummary(s), Description: s.Description, LogomarkURL: s.LogomarkURL}
}

func Sponsors(sponsors []models.Sponsor) []Sponsor {
	out := make([]Sponsor, len(sponsors))
	for i := range sponsors {
		out[i] = NewSponsor(&sponsors[i])
	}
	return out
}

func SponsorSummaries(sponsors []models.Sponsor) []SponsorSummary {
	out := make([]SponsorSummary, len(sponsors))
	for i := range sponsors {
		out[i] = NewSponsorSummary(&sponsors[i])
	}
	return out
}

type SessionSponsor struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	LogoURL     *string `json:"logoUrl"`
	LogomarkURL *string `json:"logomarkUrl"`
	LogoBg      *string `json:"logoBg"`
}

type Session struct {
	ID              string           `json:"id"`
	Title           string           `json:"title"`
	Description     *string          `json:"description"`
	Order           *int64           `json:"order"`
	Kind            string           `json:"kind"`
	SponsorID       *string          `json:"sponsorId"`
	DurationMinutes *int64           `json:"durationMinutes"`
	Speakers        []SpeakerSummary `json:"speakers"`
	Sponsor         *SessionSponsor  `json:"sponsor"`
}

func NewSession(s *models.Session) Session {
	speakers := make([]SpeakerSummary, len(s.Speakers))
	for i := range s.Speakers {
		speakers[i] = NewSpeakerSummary(&s.Speakers[i])
	}
	var sponsor *SessionSponsor
	if s.Sponsor != nil {
		sponsor = &SessionSponsor{
			ID:          s.Sponsor.ID,
			Name:        s.Sponsor.Name,
			LogoURL:     s.Sponsor.LogoURL,
			LogomarkURL: s.Sponsor.LogomarkURL,
			LogoBg:      s.Sponsor.LogoBg,
		}
	}
	return Session{
		ID:              s.ID,
		Title:           s.Title,
		Description:     s.Description,
		Order:           s.Order,
		Kind:            s.Kind,
		SponsorID:       s.SponsorID,
		DurationMinutes: s.DurationMinutes,
		Speakers:        speakers,
		Sponsor:         sponsor,
	}
}

// SpeakerSession is SessionTransformer's forSpeakerProfile variant.
type SpeakerSession struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	EventID    *string `json:"eventId"`
	EventSlug  *string `json:"eventSlug"`
	EventTitle *string `json:"eventTitle"`
	EventDate  *string `json:"eventDate"`
}

func NewSpeakerSession(s *models.Session) SpeakerSession {
	out := SpeakerSession{ID: s.ID, Title: s.Title}
	if e := s.Event; e != nil {
		out.EventID, out.EventSlug, out.EventTitle = &e.ID, &e.Slug, &e.Title
		out.EventDate = new(ShortDate(e.EventDate))
	}
	return out
}

// speakerSessionKinds are the session kinds whose users count as the meetup's
// speakers; intro/quiz hosts and sponsored-segment reps don't.
var speakerSessionKinds = map[string]bool{"talk": true, "other": true}

type Event struct {
	ID                string           `json:"id"`
	Slug              string           `json:"slug"`
	Title             string           `json:"title"`
	Description       *string          `json:"description"`
	Date              string           `json:"date"`
	StartTime         *string          `json:"startTime"`
	Venue             *string          `json:"venue"`
	Location          *string          `json:"location"`
	AttendeeCount     int64            `json:"attendeeCount"`
	AcceptingRsvp     bool             `json:"acceptingRsvp"`
	Status            string           `json:"status"`
	Album             *string          `json:"album"`
	CoverThumbnailURL *string          `json:"coverThumbnailUrl"`
	UpdatedAt         *string          `json:"updatedAt"`
	Sessions          []Session        `json:"sessions"`
	Speakers          []SpeakerSummary `json:"speakers"`
	Sponsors          []SponsorSummary `json:"sponsors"`
}

type Photo struct {
	ID           string  `json:"id"`
	PhotoURL     string  `json:"photoUrl"`
	ThumbnailURL string  `json:"thumbnailUrl"`
	Caption      *string `json:"caption"`
	Order        *int64  `json:"order"`
}

type EventDetail struct {
	Event           `json:",inline"`
	EndTime         *string `json:"endTime"`
	SeatsAvailable  *int64  `json:"seatsAvailable"`
	RsvpClosingDate *string `json:"rsvpClosingDate"`
	RsvpLink        *string `json:"rsvpLink"`
	CoverImageURL   *string `json:"coverImageUrl"`
	ParkingLocation *string `json:"parkingLocation"`
	MapURL          *string `json:"mapUrl"`
	Photos          []Photo `json:"photos"`
}

// NewEvent mirrors EventTransformer#toObject. Relations that weren't loaded
// come out as empty lists, as they do in Adonis.
func NewEvent(e *models.Event) Event {
	sessions := make([]Session, len(e.Sessions))
	speakers := []SpeakerSummary{}
	seen := map[string]bool{}
	for i := range e.Sessions {
		session := &e.Sessions[i]
		sessions[i] = NewSession(session)
		if !speakerSessionKinds[session.Kind] {
			continue
		}
		for j := range session.Speakers {
			speaker := &session.Speakers[j]
			if !seen[speaker.ID] {
				seen[speaker.ID] = true
				speakers = append(speakers, NewSpeakerSummary(speaker))
			}
		}
	}

	var cover *string
	if len(e.Photos) > 0 {
		cover = new(Thumbnail(e.Photos[0].PhotoURL, 600))
	}

	return Event{
		ID:                e.ID,
		Slug:              e.Slug,
		Title:             e.Title,
		Description:       e.Description,
		Date:              ISODate(e.EventDate),
		StartTime:         e.StartTime,
		Venue:             e.Venue,
		Location:          e.Location,
		AttendeeCount:     e.AttendeeCount,
		AcceptingRsvp:     e.AcceptingRsvp,
		Status:            e.Status,
		Album:             e.AlbumName,
		CoverThumbnailURL: cover,
		UpdatedAt:         isoTimePtr(e.UpdatedAt),
		Sessions:          sessions,
		Speakers:          speakers,
		Sponsors:          SponsorSummaries(e.Sponsors),
	}
}

func Events(events []models.Event) []Event {
	out := make([]Event, len(events))
	for i := range events {
		out[i] = NewEvent(&events[i])
	}
	return out
}

// NewEventDetail mirrors EventTransformer#detail.
func NewEventDetail(e *models.Event) EventDetail {
	photos := make([]Photo, len(e.Photos))
	for i, p := range e.Photos {
		photos[i] = Photo{
			ID:           p.ID,
			PhotoURL:     p.PhotoURL,
			ThumbnailURL: Thumbnail(p.PhotoURL, 800),
			Caption:      p.Caption,
			Order:        p.Order,
		}
	}
	return EventDetail{
		Event:           NewEvent(e),
		EndTime:         e.EndTime,
		SeatsAvailable:  e.SeatsAvailable,
		RsvpClosingDate: isoDatePtr(e.RsvpClosingDate),
		RsvpLink:        e.RsvpLink,
		CoverImageURL:   e.CoverImageURL,
		ParkingLocation: e.ParkingLocation,
		MapURL:          e.MapURL,
		Photos:          photos,
	}
}

type Rsvp struct {
	ID        string  `json:"id"`
	Status    string  `json:"status"`
	Notes     *string `json:"notes"`
	CreatedAt string  `json:"createdAt"`
}

func NewRsvp(r *models.Rsvp) Rsvp {
	return Rsvp{ID: r.ID, Status: r.Status, Notes: r.Notes, CreatedAt: ISOTime(r.CreatedAt)}
}
