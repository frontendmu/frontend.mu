// Package publicapi serves the read-only, CORS-open meetups API under
// /api/public/v1.
package publicapi

import (
	"net/http"
	"regexp"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/transform"
)

const cacheControl = "public, max-age=60, stale-while-revalidate=300"

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func published() *model.Builder[models.Event] {
	return model.Query[models.Event]().
		WhereEq("status", "published").
		WithQuery("sessions", func(q *model.Builder[models.EventSession]) *model.Builder[models.EventSession] {
			return q.OrderBy("order").With("speakers", "sponsor")
		}).
		With("sponsors")
}

func json(value any) *web.Response {
	return web.JSON(value).WithHeader("Cache-Control", cacheControl)
}

func Index(r *web.Request) *web.Response {
	events, err := published().
		OrderByDesc("event_date").
		WithQuery("photos", func(q *model.Builder[models.EventPhoto]) *model.Builder[models.EventPhoto] {
			return q.OrderBy("order").Limit(1)
		}).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return json(transform.Events(events))
}

func Show(r *web.Request) *web.Response {
	key := r.PathValue("idOrSlug")
	column := "slug"
	if uuid.MatchString(key) {
		column = "id"
	}
	event, err := published().WhereEq(column, key).With("photos").First(r)
	if err != nil {
		return web.Fail(err)
	}
	return json(transform.NewEventDetail(&event))
}

func Next(r *web.Request) *web.Response {
	// event_date holds "YYYY-MM-DD HH:MM:SS", so today's date compares as text.
	today := date.Now(r).UTC().Format("2006-01-02")
	event, err := published().
		WhereGe("event_date", today).
		OrderBy("event_date").
		With("photos").
		First(r)
	if db.IsNotFound(err) {
		return web.JSON(map[string]string{"error": "No upcoming meetup"}).WithStatus(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return json(transform.NewEventDetail(&event))
}
