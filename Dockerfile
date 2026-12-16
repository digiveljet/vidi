# ── 0. Version: the release tag this checkout is on (year.month.N), else the
#       commit. No git checkout in the build context → "dev". ───────────────────
FROM alpine:3.24 AS version
RUN apk add --no-cache git
RUN --mount=type=bind,target=/src \
    git -C /src -c safe.directory=/src describe --tags --always > /version 2>/dev/null \
    || echo dev > /version

# ── 1. Frontend (Vue 3 + Vite) ────────────────────────────────────────────────
FROM oven/bun:1 AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/bun.lock ./
RUN bun install --frozen-lockfile
COPY frontend/ ./
RUN bun run build

# ── 2. Backend (Go, pure-Go SQLite — no CGO needed) ───────────────────────────
FROM golang:1.27-alpine3.24 AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY backend/ ./backend/
# VIDI_VERSION overrides the detected version, e.g. --build-arg VIDI_VERSION=2026.12.1
ARG VIDI_VERSION
COPY --from=version /version /version
RUN v="${VIDI_VERSION:-$(cat /version)}" && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=$v" -o vidi-server ./backend

# ── 3. Runtime ────────────────────────────────────────────────────────────────
FROM alpine:3.24
# ca-certificates: HTTPS calls to TMDB/OMDB. tzdata: nightly refresh schedule.
# su-exec: the entrypoint drops from root to the vidi user.
RUN apk add --no-cache ca-certificates tzdata su-exec \
 && addgroup -S -g 1000 vidi \
 && adduser -S -D -H -u 1000 -G vidi -h /app vidi
WORKDIR /app
COPY --from=backend /src/vidi-server ./
COPY --from=frontend /src/frontend/dist ./frontend/dist
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN mkdir -p /app/data /app/posters && chown vidi:vidi /app/data /app/posters
VOLUME ["/app/data", "/app/posters"]

# Inside a container the server must listen on all interfaces for the published
# port to work. Control real exposure with the host-side port mapping instead.
ENV HOST=0.0.0.0 \
    DB_PATH=/app/data/movies.db
EXPOSE 8794
ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["./vidi-server"]
