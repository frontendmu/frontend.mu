package sponsors

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/seo"
	"app/transform"
)

func Index(r *web.Request) *web.Response {
	seo.Set(r, seo.Input{
		Title:       "Sponsors",
		Description: "Companies that help keep coders.mu meetups running — sponsoring venues, food, and equipment.",
		Canonical:   "/sponsors",
	})

	sponsors, err := model.Query[models.Sponsor]().WhereEq("status", "active").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("sponsors", inertia.Props{"sponsors": transform.Sponsors(sponsors)})
}

func Show(r *web.Request) *web.Response {
	sponsor, err := model.FromRoute[models.Sponsor](r, "id")
	if err != nil {
		return web.Fail(err)
	}

	// The cards only need the meetups themselves, not their sessions.
	if err := model.LoadQuery(r, &sponsor, "events", func(q *model.Builder[models.Event]) *model.Builder[models.Event] {
		return q.OrderByDesc("event_date")
	}); err != nil {
		return web.Fail(err)
	}

	seo.Set(r, seo.Input{
		Title:       sponsor.Name,
		Description: sponsor.Name + " sponsors coders.mu. View their support history and learn more about them.",
		Canonical:   "/sponsor/" + sponsor.ID,
		OgType:      "profile",
	})

	return inertia.Render("sponsor", inertia.Props{
		"sponsor": transform.NewSponsor(&sponsor),
		"meetups": transform.Events(sponsor.Events),
	})
}
