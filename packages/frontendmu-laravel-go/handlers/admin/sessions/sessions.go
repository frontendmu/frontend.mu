// Package sessions is the JSON API the meetup editor uses for a meetup's
// talks and other agenda slots, and the speakers on them.
package sessions

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/models"
	"app/policies"
	"app/transform"
)

var kinds = []string{"talk", "intro", "sponsored", "break", "photo", "quiz", "other"}

// SessionForm creates and updates a session. On update, a field the client
// leaves out keeps its value: the sponsor, the duration and the speakers.
type SessionForm struct {
	Title           string                         `json:"title"`
	Description     *string                        `json:"description"`
	Order           *int64                         `json:"order"`
	Kind            *string                        `json:"kind"`
	SponsorID       validation.Sometimes[*string]  `json:"sponsorId"`
	DurationMinutes validation.Sometimes[*int64]   `json:"durationMinutes"`
	SpeakerIDs      validation.Sometimes[[]string] `json:"speakerIds"`
}

func (f *SessionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(3), rule.Max(255)),
		rule.Field(&f.Order, rule.Min(1)),
		rule.Field(&f.Kind, rule.In(kinds...)),
		rule.Field(&f.SponsorID, rule.UUID),
		rule.Field(&f.DurationMinutes, rule.Min(1), rule.Max(1440)),
		rule.Field(&f.SpeakerIDs, rule.Each(rule.UUID)),
	)
}

func speakerLinks(ctx context.Context, ids []string) map[string]db.Values {
	links := make(map[string]db.Values, len(ids))
	for _, id := range ids {
		links[id] = db.Values{"created_at": date.Now(ctx)}
	}
	return links
}

func respond(r *web.Request, status int, message string, session *models.Session) *web.Response {
	if err := model.Load(r, session, "speakers"); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"message": message, "session": transform.NewSession(session)}).WithStatus(status)
}

func Index(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "eventId")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.CreateSession()); denied != nil {
		return denied
	}
	sessions, err := model.Query[models.Session]().WhereEq("event_id", event.ID).With("speakers", "sponsor").OrderBy("order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"sessions": transform.Sessions(sessions)})
}

func Store(r *web.Request) *web.Response {
	event, err := model.FromRoute[models.Event](r, "eventId")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.CreateSession()); denied != nil {
		return denied
	}
	form, err := r.Validate[SessionForm]()
	if err != nil {
		return web.Fail(err)
	}

	session := models.Session{EventID: event.ID, Title: form.Title, Description: form.Description, Order: form.Order, Kind: "talk"}
	if form.Kind != nil {
		session.Kind = *form.Kind
	}
	if session.Kind == "sponsored" {
		session.SponsorID = form.SponsorID.Value
	}
	session.DurationMinutes = form.DurationMinutes.Value

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &session); err != nil {
			return err
		}
		if len(form.SpeakerIDs.Value) == 0 {
			return nil
		}
		return model.AttachWith(ctx, &session, "speakers", speakerLinks(ctx, form.SpeakerIDs.Value))
	})
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, http.StatusCreated, "Session created successfully", &session)
}

func Show(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.Session](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditSession()); denied != nil {
		return denied
	}
	if err := model.Load(r, &session, "speakers", "event"); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"session": transform.NewAdminSession(&session)})
}

func Update(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.Session](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditSession()); denied != nil {
		return denied
	}
	form, err := r.Validate[SessionForm]()
	if err != nil {
		return web.Fail(err)
	}

	kind := session.Kind
	if form.Kind != nil {
		kind = *form.Kind
	}
	// Leaving "sponsored" drops the sponsor, so it can't resurface if the
	// kind flips back later.
	var sponsorID *string
	if kind == "sponsored" {
		sponsorID = session.SponsorID
		if form.SponsorID.Present {
			sponsorID = form.SponsorID.Value
		}
	}
	values := db.Values{
		"title":       form.Title,
		"description": form.Description,
		"order":       form.Order,
		"kind":        kind,
		"sponsor_id":  sponsorID,
	}
	if form.DurationMinutes.Present {
		values["duration_minutes"] = form.DurationMinutes.Value
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &session, values); err != nil {
			return err
		}
		if !form.SpeakerIDs.Present {
			return nil
		}
		_, err := model.SyncWith(ctx, &session, "speakers", speakerLinks(ctx, form.SpeakerIDs.Value))
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return respond(r, http.StatusOK, "Session updated successfully", &session)
}

func Destroy(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.Session](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.DeleteSession()); denied != nil {
		return denied
	}
	if err := model.Delete(r, &session); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"message": "Session deleted successfully"})
}

func AddSpeaker(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.Session](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditSession()); denied != nil {
		return denied
	}
	speaker, err := model.FromRoute[models.User](r, "speakerId")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.AttachWith(r, &session, "speakers", speakerLinks(r, []string{speaker.ID})); err != nil {
		return web.Fail(err)
	}
	return respond(r, http.StatusOK, "Speaker added to session successfully", &session)
}

func RemoveSpeaker(r *web.Request) *web.Response {
	session, err := model.FromRoute[models.Session](r, "id")
	if err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditSession()); denied != nil {
		return denied
	}
	if _, err := model.Detach(r, &session, "speakers", r.PathValue("speakerId")); err != nil {
		return web.Fail(err)
	}
	return respond(r, http.StatusOK, "Speaker removed from session successfully", &session)
}

func AvailableSpeakers(r *web.Request) *web.Response {
	if denied := admin.Authorize(r, policies.CreateSession()); denied != nil {
		return denied
	}
	users, err := model.Query[models.User]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"speakers": transform.AssignableSpeakers(users)})
}
