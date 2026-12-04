package speakers

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/pages"
	"app/models"
	"app/policies"
	"app/seo"
	"app/transform"
)

// All returns everyone who has spoken at a meetup, featured speakers first.
func All(r *web.Request) ([]models.User, error) {
	return model.Query[models.User]().Has("sessions").OrderByDesc("featured").OrderBy("name").Get(r)
}

func Index(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{
		Title:       "Speakers",
		Description: "People who have shared their knowledge at coders.mu meetups — from junior devs to seasoned engineers.",
		Canonical:   "/speakers",
	})

	speakers, err := All(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("speakers/index", inertia.Props{"speakers": transform.Speakers(speakers)})
}

// Show renders a speaker's profile. Many speaker ids from the old Directus
// site no longer exist; those answer 410 so search engines drop them.
func Show(r *web.Request) *web.Response {
	speaker, err := model.Query[models.User]().
		WhereEq("id", r.PathValue("id")).
		With("sessions.event").
		First(r)
	if db.IsNotFound(err) {
		return pages.Missing(r, "Speaker not found", http.StatusGone)
	}
	if err != nil {
		return web.Fail(err)
	}

	sessions := speaker.Sessions
	slices.SortStableFunc(sessions, func(a, b models.Session) int {
		return cmp.Compare(eventMillis(b), eventMillis(a))
	})
	profile := make([]transform.SpeakerSession, len(sessions))
	for i := range sessions {
		profile[i] = transform.NewSpeakerSession(&sessions[i])
	}

	canEdit, err := auth.Can(r, policies.EditSpeaker())
	if err != nil {
		return web.Fail(err)
	}

	description := speaker.Name + " on coders.mu."
	if n := len(sessions); n > 0 {
		plural := "s"
		if n == 1 {
			plural = ""
		}
		description = fmt.Sprintf("%s has spoken at %d coders.mu meetup%s.", speaker.Name, n, plural)
	}
	avatar := ""
	if speaker.AvatarURL != nil {
		avatar = *speaker.AvatarURL
	}
	seo.Set(r, seo.Input{
		Title:       speaker.Name,
		Description: description,
		Canonical:   "/speaker/" + speaker.ID,
		OgType:      "profile",
		OgImage:     avatar,
		Noindex:     new(len(sessions) == 0),
	})

	return inertia.Render("speakers/show", inertia.Props{
		"speaker":  transform.NewSpeaker(&speaker),
		"sessions": profile,
		"canEdit":  canEdit,
	})
}

func eventMillis(s models.Session) int64 {
	if s.Event == nil {
		return 0
	}
	return s.Event.EventDate.UnixMilli()
}
