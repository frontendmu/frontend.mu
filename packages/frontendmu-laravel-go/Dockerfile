# Build context is this package:
#   docker build -t coders-mu packages/frontendmu-laravel-go
# Base images are pinned to exact releases, so a toolchain bump is an explicit
# commit.

# --- Frontend: Vite writes public/build ---
FROM node:24.22.1-bookworm-slim AS assets
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY vite.config.ts ./
COPY resources ./resources
RUN npm run build

# --- Server: one static binary (pure-Go SQLite, so no cgo) ---
FROM golang:1.27.0-bookworm AS server
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .
RUN mkdir -p /out/storage/app /out/storage/framework /out/storage/logs /out/data

# --- Runtime ---
FROM gcr.io/distroless/static-debian12
WORKDIR /app

COPY --from=server /out/app ./app
COPY --from=server /out/storage ./storage
COPY --from=server /out/data ./data
COPY --from=assets /app/public/build ./public/build
COPY public/favicon.svg public/noise.svg public/robots.txt ./public/
COPY public/.well-known ./public/.well-known
COPY database/data ./database/data

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr \
    SESSION_DRIVER=database \
    CACHE_STORE=database \
    QUEUE_CONNECTION=database \
    DATABASE_URL=sqlite:///app/data/coders.sqlite3 \
    UPLOADS_ROOT=/app/data/uploads

EXPOSE 8000
ENTRYPOINT ["/app/app"]
