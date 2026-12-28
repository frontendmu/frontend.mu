package transform

import (
	"app/models"
)

// AdminSession is SessionTransformer's forAdminDetail variant.
type AdminSession struct {
	Session    `json:",inline"`
	EventID    *string `json:"eventId"`
	EventTitle *string `json:"eventTitle"`
	EventDate  *string `json:"eventDate"`
}

func NewAdminSession(s *models.EventSession) AdminSession {
	out := AdminSession{Session: NewSession(s)}
	if e := s.Event; e != nil {
		out.EventID, out.EventTitle = &e.ID, &e.Title
		out.EventDate = new(ShortDate(e.EventDate))
	}
	return out
}

func Sessions(sessions []models.EventSession) []Session {
	out := make([]Session, len(sessions))
	for i := range sessions {
		out[i] = NewSession(&sessions[i])
	}
	return out
}

// AdminSpeaker is SpeakerTransformer's forAdminIndex variant.
type AdminSpeaker struct {
	Speaker      `json:",inline"`
	Email        *string `json:"email"`
	SessionCount int     `json:"sessionCount"`
}

func AdminSpeakers(users []models.User) []AdminSpeaker {
	out := make([]AdminSpeaker, len(users))
	for i := range users {
		out[i] = AdminSpeaker{Speaker: NewSpeaker(&users[i]), Email: users[i].Email, SessionCount: len(users[i].Sessions)}
	}
	return out
}

// AssignableSpeaker is SpeakerTransformer's forAssignment variant.
type AssignableSpeaker struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Email          *string `json:"email"`
	AvatarURL      *string `json:"avatarUrl"`
	GithubUsername *string `json:"githubUsername"`
}

func AssignableSpeakers(users []models.User) []AssignableSpeaker {
	out := make([]AssignableSpeaker, len(users))
	for i, u := range users {
		out[i] = AssignableSpeaker{ID: u.ID, Name: u.Name, Email: u.Email, AvatarURL: u.Avatar(), GithubUsername: u.GithubUsername}
	}
	return out
}

// AdminSponsor is SponsorTransformer's forAdminEdit variant.
type AdminSponsor struct {
	Sponsor    `json:",inline"`
	EventCount int `json:"eventCount"`
}

type Role struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type Permission struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

// RoleWithPermissions is RoleTransformer's forAdminEdit variant.
type RoleWithPermissions struct {
	Role        `json:",inline"`
	Permissions []Permission `json:"permissions"`
}

func NewRole(r *models.Role) Role { return Role{ID: r.ID, Name: r.Name, Description: r.Description} }

func Roles(roles []models.Role) []Role {
	out := make([]Role, len(roles))
	for i := range roles {
		out[i] = NewRole(&roles[i])
	}
	return out
}

func RolesWithPermissions(roles []models.Role) []RoleWithPermissions {
	out := make([]RoleWithPermissions, len(roles))
	for i := range roles {
		permissions := make([]Permission, len(roles[i].Permissions))
		for j, p := range roles[i].Permissions {
			permissions[j] = Permission{ID: p.ID, Name: p.Name, Description: p.Description}
		}
		out[i] = RoleWithPermissions{Role: NewRole(&roles[i]), Permissions: permissions}
	}
	return out
}

// AdminUser is AdminUserTransformer's toObject.
type AdminUser struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Email             *string `json:"email"`
	GithubUsername    *string `json:"githubUsername"`
	AvatarURL         *string `json:"avatarUrl"`
	Featured          bool    `json:"featured"`
	IsOrganizer       bool    `json:"isOrganizer"`
	IsCommunityMember bool    `json:"isCommunityMember"`
	CreatedAt         string  `json:"createdAt"`
}

func NewAdminUser(u *models.User) AdminUser {
	return AdminUser{
		ID:                u.ID,
		Name:              u.Name,
		Email:             u.Email,
		GithubUsername:    u.GithubUsername,
		AvatarURL:         u.Avatar(),
		Featured:          u.Featured,
		IsOrganizer:       u.IsOrganizer,
		IsCommunityMember: u.IsCommunityMember,
		CreatedAt:         ISOTime(u.CreatedAt),
	}
}

// AdminUserListed is the forAdminIndex variant.
type AdminUserListed struct {
	AdminUser `json:",inline"`
	Roles     []Role `json:"roles"`
}

func AdminUsersListed(users []models.User) []AdminUserListed {
	out := make([]AdminUserListed, len(users))
	for i := range users {
		out[i] = AdminUserListed{AdminUser: NewAdminUser(&users[i]), Roles: Roles(users[i].Roles)}
	}
	return out
}

type AdminUserRsvp struct {
	ID         string  `json:"id"`
	EventID    string  `json:"eventId"`
	EventTitle string  `json:"eventTitle"`
	EventDate  *string `json:"eventDate"`
	Status     string  `json:"status"`
}

// AdminUserDetail is the forAdminEdit variant.
type AdminUserDetail struct {
	AdminUser   `json:",inline"`
	Bio         *string               `json:"bio"`
	LinkedinURL *string               `json:"linkedinUrl"`
	TwitterURL  *string               `json:"twitterUrl"`
	WebsiteURL  *string               `json:"websiteUrl"`
	Title       *string               `json:"title"`
	Roles       []RoleWithPermissions `json:"roles"`
	Permissions []string              `json:"permissions"`
	Sessions    []SpeakerSession      `json:"sessions"`
	Rsvps       []AdminUserRsvp       `json:"rsvps"`
}

func NewAdminUserDetail(u *models.User, permissions []string) AdminUserDetail {
	sessions := make([]SpeakerSession, len(u.Sessions))
	for i := range u.Sessions {
		sessions[i] = NewSpeakerSession(&u.Sessions[i])
	}
	rsvps := []AdminUserRsvp{}
	for _, r := range u.Rsvps {
		if e := r.Event; e != nil {
			rsvps = append(rsvps, AdminUserRsvp{ID: r.ID, EventID: e.ID, EventTitle: e.Title, EventDate: new(ShortDate(e.EventDate)), Status: r.Status})
		}
	}
	return AdminUserDetail{
		AdminUser:   NewAdminUser(u),
		Bio:         u.Bio,
		LinkedinURL: u.LinkedinURL,
		TwitterURL:  u.TwitterURL,
		WebsiteURL:  u.WebsiteURL,
		Title:       u.Title,
		Roles:       RolesWithPermissions(u.Roles),
		Permissions: permissions,
		Sessions:    sessions,
		Rsvps:       rsvps,
	}
}

type AttendeeUser struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	Email          *string `json:"email"`
	GithubUsername *string `json:"githubUsername"`
	AvatarURL      *string `json:"avatarUrl"`
	Phone          *string `json:"phone"`
	ContactMethod  *string `json:"contactMethod"`
}

// AdminAttendee is AdminAttendeeTransformer's toObject.
type AdminAttendee struct {
	RsvpID   string        `json:"rsvpId"`
	Status   string        `json:"status"`
	Notes    *string       `json:"notes"`
	Meal     *string       `json:"meal"`
	RsvpedAt string        `json:"rsvpedAt"`
	User     *AttendeeUser `json:"user"`
}

// phoneForOrganizers is the phone of a member who is coming, or waiting, and
// asked to be reached by phone. Nobody else's number leaves their profile.
func phoneForOrganizers(r models.Rsvp) *string {
	if r.Status == "cancelled" || r.User.ContactMethod == nil || *r.User.ContactMethod != "phone" {
		return nil
	}
	return r.User.Phone
}

func AdminAttendees(rsvps []models.Rsvp) []AdminAttendee {
	out := make([]AdminAttendee, len(rsvps))
	for i, r := range rsvps {
		out[i] = AdminAttendee{RsvpID: r.ID, Status: r.Status, Notes: r.Notes, Meal: r.Meal, RsvpedAt: ISOTime(r.CreatedAt)}
		if u := r.User; u != nil {
			out[i].User = &AttendeeUser{
				ID: u.ID, Name: u.Name, Email: u.Email, GithubUsername: u.GithubUsername, AvatarURL: u.Avatar(),
				Phone: phoneForOrganizers(r), ContactMethod: u.ContactMethod,
			}
		}
	}
	return out
}

// NewPhoto is the gallery photo of meetup pages and the photo endpoints.
func NewPhoto(p *models.EventPhoto) Photo {
	return Photo{ID: p.ID, PhotoURL: p.PhotoURL, ThumbnailURL: Thumbnail(p.PhotoURL, 800), Caption: p.Caption, Order: p.Order}
}
