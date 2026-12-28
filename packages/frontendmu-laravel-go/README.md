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

`go test ./...` runs the Go tests. The browser and HTTP checks in `packages/frontendmu-parity` run against a Laravel Go server on a fresh copy of the seed data:

```sh
pnpm --filter frontendmu-parity test:go
```

The suite was written to prove parity with the Adonis app. Adonis is retired, and the Go app now differs from it on purpose (the RSVP details dialog, for one), so runs no longer compare the two. `PARITY_REFERENCE=adonis` still compares the pages neither app has changed.

Set `PARITY_STORAGE_URL` (plus `R2_ENDPOINT`, `R2_BUCKET`, `R2_ACCESS_KEY_ID`, `R2_SECRET_ACCESS_KEY`) to run the Go target's uploads against an S3-compatible bucket, such as R2 or a local MinIO serving `PARITY_STORAGE_URL` publicly.

## Schema

`database/migrations` owns the schema, in Laravel's conventions: `event_sessions` for meetup talks (Laravel's `sessions` table holds login sessions), `event_session_user`, `event_sponsor`, `role_user` and `permission_role` pivots, and the framework's `sessions`, `cache` and `jobs` tables. Ids stay UUIDs, so links to meetups, speakers and sponsors keep working. The roles migration creates the four roles and 28 permissions the policies check.

`adonis:import` copies users, role assignments, sponsors, meetups, sessions and their speakers, photos and RSVPs from `ADONIS_DATABASE_URL`, keeping ids, timestamps and stored file URLs, in one transaction. It refuses a database that already has users, and an Adonis database migrated past the schema it knows.

## Accounts

Imported passwords keep their Adonis scrypt hashes; each becomes bcrypt at its owner's next login. Anyone who forgot their password, or never had one, uses "Forgot password?" on the login page: `/forgot-password` emails a reset link (through Resend, by the `worker` service) that sets a new password. Google sign-in links an existing account by email as before.

New members verify their email before they can RSVP: registration emails a link, `/email/verify` sends another, and a banner reminds them. Members who joined before verification existed, Google sign-ins and anyone who resets their password count as verified. Registration and password reset carry a Cloudflare Turnstile check (`TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY`), so bots can't spend the mail quota. In production, reset and verification switch on only once `MAIL_MAILER` sends real mail (not `log`).

## Deploy

`Dockerfile` builds a 40 MB image (build context: this package). `docker-compose.yml` runs it behind Caddy, which compresses responses, with a `worker` for queued mail, keeping the database in `./data` (`/app/data/coders.sqlite3`, ignored by git). The server's `.env`, next to the compose file and never committed:

| Variable | Value |
|---|---|
| `APP_KEY` | new, from `key:generate --show` (Adonis keys aren't Laravel keys, so everyone signs in again once) |
| `APP_URL`, `DOMAIN` | `https://coders.mu`, `coders.mu` (Caddy's site address; `www.` redirects to it) |
| `DRIVE_DISK`, `R2_*`, `CDN_BASE_URL` | as in the Adonis `.env`: same buckets, so stored photo and logo URLs keep working |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | as in the Adonis `.env` (same callback path) |
| `MAIL_MAILER`, `RESEND_API_KEY` | `log` until a sending domain is set up; then `resend` and its key |
| `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME` | an address on the sending domain, `coders.mu` |
| `TURNSTILE_SITE_KEY`, `TURNSTILE_SECRET_KEY` | the Turnstile widget's keys (Cloudflare dashboard → Turnstile) |

Releasing to the `production` branch runs `.github/workflows/deploy-laravel-go.yml`: it pushes `ghcr.io/frontendmu/frontend.mu/laravel-go:latest` (and `:<sha>`), then runs `deploy.sh` on the server, which backs up the database to `data/backups` (`db:backup`, ten kept), migrates it and restarts the stack.

## Switching over

The two apps never run at the same time. Once the image is on GHCR and `.env` is in place, on the server:

```sh
cd /root/frontend.mu && git pull
packages/frontendmu-laravel-go/switch-over.sh
```

It stops the Adonis stack, copies its database to `data/` (a timestamped copy and `adonis.sqlite3`), migrates a new database, runs `adonis:import`, carries Caddy's TLS certificates over and starts this stack. If any step fails, or `/up` doesn't answer within a minute, it deletes the new database and starts Adonis again. The Adonis deploy workflow only runs by hand from now on.

To go back: `docker compose down`, then `docker compose -f ../frontendmu-adonis/docker-compose.yml up -d`. The Adonis database is untouched, so anything changed here after the switch stays here.
