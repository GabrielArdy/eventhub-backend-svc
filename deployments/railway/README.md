# Railway Deployment

One GitHub repo (this monorepo), one Railway project, one Railway **service**
per Dockerfile — 8 backend services + the gateway, each built independently
from the repo root. Postgres, Redis, and NATS run as their own Railway
resources. This mirrors `deployments/docker/docker-compose.yml` for local
dev; Railway is the actual deploy target, the elaborate Kubernetes setup in
`docs/eventhub_tech/23-deployment-architecture.md` is a future-state doc, not
what's running today.

## Why the Dockerfiles needed fixing first

`proto/**/*.pb.go`, each service's `generated/sqlc/`, and the gateway's
`generated/openapi/` are all gitignored (`06-monorepo-structure.md` §3.7) —
intentional, generated code doesn't belong in git. But that means a fresh
`git clone` (exactly what Railway's builder does) doesn't have them either.
Every Dockerfile now regenerates them at build time via `make gen-module`
(see `Makefile`'s `install-tools`/`gen-module`/`build-module` targets) instead
of assuming they already exist on disk. Verified with real `docker build`
runs against `services/auth-service/Dockerfile` and `apps/gateway/Dockerfile`
before rolling the pattern out to the rest — this is not theoretical.

The repo's root `go.work` also isn't copied into any image: it lists all 19
modules, and a single service's build context only has that one service plus
`pkg/*` and `proto`. Each Dockerfile runs `go work init ./proto ./services/X
./pkg/*` instead — a scoped workspace covering only what's actually present.

## Per-service Railway settings

Each service already ships a `railway.json` next to its Dockerfile
(`services/*/railway.json`, `apps/gateway/railway.json`). In the Railway
dashboard, for each service:

| Setting | Value |
|---|---|
| Root Directory | leave blank (repo root) — every Dockerfile expects the build context to be the repo root, not the service's own subdirectory |
| Config File Path | `services/auth-service/railway.json` (etc.) — since Root Directory is blank, this path is already repo-root-relative |
| Public networking | **gateway only** — generate a domain for it. Backend services get none; they're reached solely via Railway's private network |

Railway's private network resolves each service at
`<service-name>.railway.internal`. Name the 8 backend Railway services to
match the Docker Compose service names (`auth-service`, `event-service`,
`ticketing-service`, `payment-service`, `attendance-service`,
`reporting-service`, `notification-service`, `media-service`) so the
`*_SERVICE_ADDR`/`MEDIA_SERVICE_URL` env vars below just work.

## Environment variables

`docker-compose.yml` hardcodes every var inline in its own `environment:`
blocks — none of that carries over to Railway, since Railway never reads
`docker-compose.yml` at all (each service is its own build/deploy unit, per
the settings above). Every service that needs env vars ships a matching
`.env.example` next to its Dockerfile/`railway.json`
(`services/*/.env.example`, `apps/gateway/.env.example`) — copy its contents
into that service's **Variables** tab (raw editor) in the Railway dashboard:

| Service | `.env.example` |
|---|---|
| auth-service | `services/auth-service/.env.example` |
| event-service | `services/event-service/.env.example` |
| ticketing-service | `services/ticketing-service/.env.example` |
| payment-service | `services/payment-service/.env.example` |
| attendance-service | `services/attendance-service/.env.example` |
| reporting-service | `services/reporting-service/.env.example` |
| notification-service | `services/notification-service/.env.example` |
| media-service | `services/media-service/.env.example` |
| gateway | `apps/gateway/.env.example` |

They use Railway's `${{ServiceName.VAR}}` reference syntax for the shared
Postgres/Redis plugins (pulls credentials live at deploy time, nothing
hardcoded) and `<name>.railway.internal` for service-to-service calls.
`JWT_PRIVATE_KEY_PEM`/`JWT_PUBLIC_KEY_PEM`/`TICKET_QR_SECRET`/SMTP+FCM creds
are left blank or marked "generate a real one" — the `docker-compose.yml`
values for these are dev-only placeholders, never reuse them here. Railway
encrypts service variables; the `.env.example` files themselves hold no real
secrets, only placeholders.

`payment-service` needs `MIDTRANS_SERVER_KEY` (Sandbox or Production key from
the Midtrans dashboard, matching `MIDTRANS_IS_PRODUCTION`) — this one **is**
real key material from day one, not a dev placeholder, since it authenticates
actual Midtrans Core API calls and signs webhook notifications
(`internal/adapter/midtrans`, `internal/usecase/process_webhook.go`).

## Data stores

- **Postgres**: one Railway Postgres plugin instance, same as Compose's
  single `postgres` container holding every service's logical database. Run
  `deployments/docker/init-databases.sh`'s `CREATE DATABASE` statements once
  against Railway's Postgres (`railway connect postgres`, or `psql
  "$DATABASE_URL"` with the Railway-provided connection string) to create
  `eventhub_auth`, `eventhub_event`, etc.
- **Redis**: Railway Redis plugin.
- **NATS**: no official Railway template. Add it as a service from the
  `nats:2-alpine` Docker image (`docker_image` build source, not a Dockerfile
  in this repo) with start command `-js`, and attach a Railway volume at
  `/data` so JetStream state survives restarts.

## Migrations

`scripts/migrate.sh <service> up` runs `goose` against `DATABASE_URL` — it's
invoked externally today (from `scripts/dev-up.sh`), never baked into a
container, and that doesn't change for Railway: the runtime images are
`distroless/static` with no shell and no `goose` binary. Run it from a CI
step (`railway run` inside the pipeline, or `DATABASE_URL=<railway's public
Postgres proxy URL> ./scripts/migrate.sh <service> up` from a developer
machine) before/after any deploy that changes schema — same as local dev,
just pointed at Railway's Postgres instead of `localhost`.

## Build cost note

Each service's Dockerfile installs `buf`/`sqlc` (prebuilt release binaries,
not `go install`ed — buf's own module graph compiles into several GB of
build cache, which isn't worth paying 8 times over) plus
`protoc-gen-go`/`protoc-gen-go-grpc`/`oapi-codegen` (tiny, `go install` is
fine for these) independently — there's no shared prebuilt base image.
Acceptable at this scale; if per-service build time becomes a problem later,
the next step is a shared builder image with these tools baked in, published
once to a registry, that every service's Dockerfile `FROM`s instead of
`golang:1.25-alpine` directly.
