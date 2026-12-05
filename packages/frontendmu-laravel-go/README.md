# frontendmu-laravel-go

The coders.mu backend on [Laravel Go](https://laravel.com/go), the successor to `packages/frontendmu-adonis`. It has its own Vue pages (`resources/js`, copied from the Adonis app's `inertia/` and maintained here) and its own SQLite schema, filled once from the Adonis database by `adonis:import`. The Adonis package stays in the repo, frozen.

## Develop

```sh
cp .env.example .env            # then: go run . key:generate
node ../frontendmu-parity/scripts/prepare-db.ts "$PWD/tmp/adonis.sqlite3"   # Adonis seed + test users
npm install
npm run build                   # or `npm run dev` alongside the server
go run . migrate
go run . adonis:import          # copies tmp/adonis.sqlite3 (ADONIS_DATABASE_URL)
go run .                        # http://localhost:8000
```

`go test ./...` runs the Go tests. The parity suite in `packages/frontendmu-parity` runs the same browser and HTTP checks against both backends and compares every page's Inertia props and head tags:

```sh
pnpm --filter frontendmu-parity test:go      # Laravel Go, compared with Adonis
pnpm --filter frontendmu-parity test:adonis  # Adonis
```

Set `PARITY_STORAGE_URL` (plus `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`) to run the Go target's uploads against an S3-compatible bucket, such as R2 or a local MinIO serving `PARITY_STORAGE_URL` publicly.

## Schema

`database/migrations` owns the schema, in Laravel's conventions: `event_sessions` for meetup talks (Laravel's `sessions` table holds login sessions), `event_session_user`, `event_sponsor`, `role_user` and `permission_role` pivots, and the framework's `sessions`, `cache` and `jobs` tables. Ids stay UUIDs, so links to meetups, speakers and sponsors keep working. The roles migration creates the four roles and 28 permissions the policies check.

`adonis:import` copies users, role assignments, sponsors, meetups, sessions and their speakers, photos and RSVPs from `ADONIS_DATABASE_URL`, keeping ids, timestamps and stored file URLs, in one transaction. It refuses a database that already has users, and an Adonis database migrated past the schema it knows.

## Accounts

Imported passwords keep their Adonis scrypt hashes; each becomes bcrypt at its owner's next login. Anyone who forgot their password, or never had one, uses "Forgot password?" on the login page: `/forgot-password` emails a reset link (through Resend, by the `worker` service) that sets a new password. Google sign-in links an existing account by email as before.

## Deploy

`Dockerfile` builds a 40 MB image (build context: this package). `docker-compose.yml` runs it behind Caddy with a `worker` for queued mail, keeping the database in `./data` (`/app/data/coders.sqlite3`). Production `.env`, next to the compose file:

| Variable | Value |
|---|---|
| `APP_KEY` | new, from `key:generate --show` (Adonis keys aren't Laravel keys, so everyone signs in again once) |
| `APP_URL` | `https://coders.mu` |
| `DRIVE_DISK`, `R2_*`, `CDN_BASE_URL` | as in the Adonis `.env`: same buckets, so stored photo and logo URLs keep working |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | as in the Adonis `.env` (same callback path) |
| `MAIL_MAILER`, `RESEND_API_KEY` | `resend` and a key for a domain verified in Resend |
| `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME` | an address on that domain, `coders.mu` |
| `ADONIS_DATABASE_URL` | `sqlite:///app/data/adonis.sqlite3`, for the import |

## Switching over

The two apps never run at the same time.

1. Build and push the image (`ghcr.io/frontendmu/frontend.mu/laravel-go`).
2. `docker compose -f ../frontendmu-adonis/docker-compose.yml down` (Adonis closes its database cleanly).
3. `mkdir -p data && cp ../frontendmu-adonis/tmp/db.production.sqlite3 data/adonis.sqlite3`
4. `docker compose run --rm app migrate --force`
5. `docker compose run --rm app adonis:import` (prints the row counts it copied)
6. `DOMAIN=coders.mu docker compose up -d`

To go back, stop this stack and start the Adonis one: its database is untouched, though anything changed here after the switch stays here.
