# Build context is the monorepo root: the Vue pages live in the Adonis package
# (resources/js is a symlink to ../../frontendmu-adonis/inertia).
#   docker build -f packages/frontendmu-laravel-go/Dockerfile .
# Base images are pinned to exact releases, as in the Adonis Dockerfile, so a
# toolchain bump is an explicit commit.

# --- Frontend: Vite writes public/build ---
FROM node:24.22.1-bookworm-slim AS assets
WORKDIR /repo/packages/frontendmu-laravel-go

COPY packages/frontendmu-laravel-go/package.json packages/frontendmu-laravel-go/package-lock.json ./
RUN npm ci

COPY packages/frontendmu-adonis/inertia /repo/packages/frontendmu-adonis/inertia
COPY packages/frontendmu-laravel-go/vite.config.ts ./
COPY packages/frontendmu-laravel-go/resources ./resources
RUN npm run build

# --- Server: one static binary (pure-Go SQLite, so no cgo) ---
FROM golang:1.27.0-bookworm AS server
WORKDIR /repo/packages/frontendmu-laravel-go

COPY packages/frontendmu-laravel-go/go.mod packages/frontendmu-laravel-go/go.sum ./
RUN go mod download

COPY packages/frontendmu-laravel-go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .
RUN mkdir -p /out/storage/app /out/storage/framework /out/storage/logs /out/data

# --- Runtime ---
# Root, unlike distroless's nonroot variant: the SQLite file and uploads live
# on a host directory that the Adonis container (also root) created.
FROM gcr.io/distroless/static-debian12
WORKDIR /app

COPY --from=server /out/app ./app
COPY --from=server /out/storage ./storage
COPY --from=server /out/data ./data
COPY --from=assets /repo/packages/frontendmu-laravel-go/public/build ./public/build
COPY packages/frontendmu-adonis/public/favicon.svg packages/frontendmu-adonis/public/noise.svg packages/frontendmu-adonis/public/robots.txt ./public/

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr \
    SESSION_DRIVER=cookie \
    CACHE_STORE=memory \
    QUEUE_CONNECTION=sync \
    DATABASE_URL=sqlite:///app/data/db.production.sqlite3 \
    UPLOADS_ROOT=/app/data/uploads

EXPOSE 8000
ENTRYPOINT ["/app/app"]
