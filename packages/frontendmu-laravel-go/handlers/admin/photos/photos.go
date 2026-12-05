// Package photos manages a meetup's photo gallery. The browser uploads each
// photo straight to storage through a signed URL, then registers it here.
package photos

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	_ "golang.org/x/image/webp"

	"github.com/google/uuid"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/media"
	"app/models"
	"app/policies"
	"app/transform"
)

const maxPhotoBytes = 10 * 1024 * 1024

var extensions = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}

type PresignForm struct {
	Kind          string `json:"kind"`
	EventID       string `json:"eventId"`
	ContentType   string `json:"contentType"`
	ContentLength int64  `json:"contentLength"`
}

func (f *PresignForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("event-photo")),
		rule.Field(&f.EventID, rule.Required, rule.UUID),
		rule.Field(&f.ContentType, rule.Required, rule.In("image/jpeg", "image/png", "image/webp")),
		rule.Field(&f.ContentLength, rule.Required, rule.Min(1), rule.Max(maxPhotoBytes)),
	)
}

// Presign hands out a five-minute upload URL for a new photo. Laravel Go signs
// local-disk uploads itself, so unlike Adonis there's no upload endpoint here.
func Presign(r *web.Request) *web.Response {
	form, err := r.Validate[PresignForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := model.Find[models.Event](r, form.EventID); err != nil {
		return web.Fail(err)
	}
	if denied := admin.Authorize(r, policies.EditEvent()); denied != nil {
		return denied
	}

	key := fmt.Sprintf("events/%s/%s.%s", form.EventID, uuid.NewString(), extensions[form.ContentType])
	upload, err := storage.Use(media.Disk).TemporaryUploadURL(r, key, 5*time.Minute)
	if err != nil {
		return web.Fail(err)
	}
	transport := "local"
	if media.Remote(r) {
		transport = "r2"
	}
	return web.JSON(map[string]any{
		"transport":       transport,
		"uploadUrl":       upload.URL,
		"uploadMethod":    upload.Method,
		"uploadFormField": nil,
		"key":             key,
		"publicUrl":       media.URL(r, key),
	})
}

func badRequest(message string) *web.Response {
	return web.JSON(map[string]string{"error": message}).WithStatus(http.StatusBadRequest)
}

// event loads the route's meetup for a user who may edit it.
func event(r *web.Request) (models.Event, *web.Response) {
	event, err := model.FromRoute[models.Event](r, "eventId")
	if err != nil {
		return event, web.Fail(err)
	}
	return event, admin.Authorize(r, policies.EditEvent())
}

type StoreForm struct {
	Key     string  `json:"key"`
	Caption *string `json:"caption"`
	Order   *int64  `json:"order"`
}

func (f *StoreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Key, rule.Required, rule.Max(512)),
		rule.Field(&f.Caption, rule.Max(500)),
		rule.Field(&f.Order, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	event, denied := event(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[StoreForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !strings.HasPrefix(form.Key, "events/"+event.ID+"/") {
		return badRequest("Key does not belong to this event")
	}
	if problem, err := checkUpload(r, form.Key); err != nil {
		return web.Fail(err)
	} else if problem != "" {
		return badRequest(problem)
	}

	order := form.Order
	if order == nil {
		last, err := db.Table("event_photos").WhereEq("event_id", event.ID).Max[*int64](r, "order")
		if err != nil {
			return web.Fail(err)
		}
		order = new(int64(0))
		if last != nil {
			*order = *last + 1
		}
	}
	photo := models.EventPhoto{
		EventID:    event.ID,
		PhotoURL:   media.URL(r, form.Key),
		StorageKey: &form.Key,
		Caption:    form.Caption,
		Order:      order,
	}
	if err := model.Create(r, &photo); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"photo": transform.NewPhoto(&photo)}).WithStatus(http.StatusCreated)
}

// checkUpload makes sure the browser stored what it was presigned for: at most
// 10 MB of a JPEG, PNG or WebP image that decodes, judged by the bytes rather
// than the name or the Content-Type it sent. A file that fails is deleted. A
// signed URL can't enforce this by itself (Laravel Go caps a local upload at
// the 16 MiB upload limit, and R2 takes whatever the browser PUTs).
func checkUpload(ctx context.Context, key string) (string, error) {
	disk := storage.Use(media.Disk)
	file, err := disk.ReadStream(ctx, key)
	if errors.Is(err, fs.ErrNotExist) {
		return "Object was not uploaded to storage", nil
	}
	if err != nil {
		return "", err
	}

	problem := "File exceeds 10 MB"
	if file.Size <= maxPhotoBytes {
		contents, err := io.ReadAll(io.LimitReader(file, maxPhotoBytes))
		if err != nil {
			file.Close()
			return "", err
		}
		problem = imageProblem(contents)
	}
	file.Close()
	if problem != "" {
		if err := disk.Delete(ctx, key); err != nil {
			return "", err
		}
	}
	return problem, nil
}

// maxPixels bounds the decoded size (a 50-megapixel RGBA image is 200 MB).
const maxPixels = 50_000_000

// imageProblem returns why contents aren't a usable photo, or "".
func imageProblem(contents []byte) string {
	config, format, err := image.DecodeConfig(bytes.NewReader(contents))
	if err != nil || !slices.Contains([]string{"jpeg", "png", "webp"}, format) {
		return "Unsupported file type"
	}
	if config.Width*config.Height > maxPixels {
		return "Image is too large"
	}
	if _, _, err := image.Decode(bytes.NewReader(contents)); err != nil {
		return "The file is not a valid image"
	}
	return ""
}

// photo loads the route's photo, which must belong to the route's meetup.
func photo(r *web.Request, event *models.Event) (models.EventPhoto, error) {
	return model.Query[models.EventPhoto]().WhereEq("id", r.PathValue("photoId")).WhereEq("event_id", event.ID).First(r)
}

type UpdateForm struct {
	Caption validation.Sometimes[*string] `json:"caption"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Caption, rule.Max(500)))
}

func Update(r *web.Request) *web.Response {
	event, denied := event(r)
	if denied != nil {
		return denied
	}
	photo, err := photo(r, &event)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Caption.Present {
		if err := model.Update(r, &photo, db.Values{"caption": form.Caption.Value}); err != nil {
			return web.Fail(err)
		}
	}
	return web.JSON(map[string]any{"photo": transform.NewPhoto(&photo)})
}

type ReorderForm struct {
	PhotoIDs []string `json:"photoIds"`
}

func (f *ReorderForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.PhotoIDs, rule.Required, rule.Min(1), rule.Each(rule.UUID)))
}

var errReorder = errors.New("reorder")

// Reorder takes every photo of the meetup in its new order.
func Reorder(r *web.Request) *web.Response {
	event, denied := event(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[ReorderForm]()
	if err != nil {
		return web.Fail(err)
	}

	seen := make(map[string]bool, len(form.PhotoIDs))
	for _, id := range form.PhotoIDs {
		if seen[id] {
			return badRequest("photoIds contains duplicates")
		}
		seen[id] = true
	}

	var message string
	err = db.Transaction(r, func(ctx context.Context) error {
		photos, err := model.Query[models.EventPhoto]().WhereEq("event_id", event.ID).Get(ctx)
		if err != nil {
			return err
		}
		if len(photos) != len(form.PhotoIDs) {
			message = "photoIds must include every photo of the event exactly once"
			return errReorder
		}
		byID := make(map[string]*models.EventPhoto, len(photos))
		for i := range photos {
			byID[photos[i].ID] = &photos[i]
		}
		for i, id := range form.PhotoIDs {
			photo, ok := byID[id]
			if !ok {
				message = "photoIds contains an id that does not belong to this event"
				return errReorder
			}
			if photo.Order == nil || *photo.Order != int64(i) {
				if err := model.Update(ctx, photo, db.Values{"order": i}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if errors.Is(err, errReorder) {
		return badRequest(message)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"ok": true})
}

// Destroy removes a photo, then its file once no other photo row points at
// it. The row goes first, so a storage failure can't leave a photo whose file
// is gone; a file left behind is only logged.
func Destroy(r *web.Request) *web.Response {
	event, denied := event(r)
	if denied != nil {
		return denied
	}
	photo, err := photo(r, &event)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &photo); err != nil {
		return web.Fail(err)
	}

	if key := photo.StorageKey; key != nil {
		shared, err := db.Table("event_photos").WhereEq("storage_key", *key).Exists(r)
		if err == nil && !shared {
			err = storage.Use(media.Disk).Delete(r, *key)
		}
		if err != nil {
			slog.ErrorContext(r, "deleting a photo's file failed", "key", *key, "error", err)
		}
	}
	return web.JSON(map[string]bool{"ok": true})
}
