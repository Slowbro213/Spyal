# ─── Backend Stage ───────────────────────────────────────────────
# Must be at least the go directive in backend/go.mod, and kept current: the Go
# standard library is linked into the binary, so the toolchain version is what
# a scanner reports for net/http, crypto/tls and html/template.
FROM golang:1.26.7 AS backend
WORKDIR /app

# Restore modules first so dependency downloads stay cached across source edits.
COPY backend/go.mod backend/go.sum ./backend/
WORKDIR /app/backend
RUN go mod download

WORKDIR /app
COPY backend ./backend
WORKDIR /app/backend
# server is what the pod runs; migrate and seed are what its init containers run.
# All three are built here so the deployed image is self-contained - there is no
# shell in the final stage to fetch or compile anything at start-up.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -a -installsuffix cgo \
    -o /app/server ./cmd/server && \
    CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -a -installsuffix cgo \
    -o /app/migrate ./cmd/migrate && \
    CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -a -installsuffix cgo \
    -o /app/seed ./cmd/seed

# ─── Frontend Stage ──────────────────────────────────────────────
# Pinned rather than :canary - a moving tag makes builds unreproducible and
# silently pulls in whatever landed upstream today. Debian-based, not alpine:
# scripts/build/build.sh is a bash script and alpine ships only ash.
FROM oven/bun:1.3.13 AS bun
WORKDIR /frontend
COPY frontend/package.json ./package.json
COPY frontend/bun.lock ./bun.lock
COPY frontend/tsconfig.json ./tsconfig.json
COPY frontend/public ./public
COPY frontend/src ./src
COPY frontend/views ./views
COPY frontend/scripts ./scripts

# The browser bundle hard-codes the origin it talks to (scripts/build/environment.sh
# rewrites HOST in src/ts/config/config.ts), so the public hostname is a *build*
# input and the resulting image is environment-specific. Defaulting to the
# committed .env.public value keeps `make docker-build` working unchanged; CI
# passes --build-arg DOMAIN=<public host> for the deployed image.
ARG DOMAIN=localhost:8080
RUN printf 'DOMAIN=%s\n' "${DOMAIN}" > ../.env.public && \
    bun i -p && bun i tailwindcss @tailwindcss/cli && bun run build

# ─── Final Stage ─────────────────────────────────────────────────
# scratch: no shell, no package manager, nothing for a scan to flag but the
# binary itself.
FROM scratch
WORKDIR /app

# The scratch image has no public trust store. Go's TLS client reads this
# conventional bundle path when validating external services such as
# Cloudflare Turnstile's Siteverify endpoint.
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt

# Copy backend binaries
COPY --from=backend /app/server ./server
COPY --from=backend /app/migrate ./migrate
COPY --from=backend /app/seed ./seed

# cmd/migrate reads ./migrations off disk (cmd/seed embeds its SQL instead).
COPY --from=backend /app/backend/migrations ./migrations

# Copy static frontend assets
COPY --from=bun /frontend/public ./public
COPY --from=bun /frontend/views ./views

USER 1000:1000

EXPOSE 8080

HEALTHCHECK NONE

# Run server
CMD ["./server"]
