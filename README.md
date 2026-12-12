# Lueur

Lueur is a **free dating app**: create an account, build a profile with photos,
discover people nearby, like or pass, match when the interest is mutual, chat
in real time, and stay in control of your privacy and safety.

Everything is free. There are no subscriptions, paywalls, paid boosts, like
limits or ads — and no billing code in the repository.

| | |
| --- | --- |
| **Mobile / web client** | Expo 54 · React Native 0.81 · React 19 · TypeScript (strict) · React Navigation · TanStack Query |
| **API** | Go 1.24 · Gin · PostgreSQL 16 · pgx (no ORM) · JWT HS256 + rotating refresh tokens · WebSocket (gorilla/websocket) |
| **Infra** | Docker · Docker Compose · GitHub Actions |

## Features

- **Accounts** — sign up, sign in, password reset by emailed code, sign out, permanent account deletion (password confirmation, removes all data and photo files).
- **Onboarding** — first name, birthdate (18+ enforced server-side), gender, who you want to meet, age range, distance, bio, city, up to 10 interests, 1–6 photos, optional approximate location.
- **Photos** — upload, replace, delete, reorder; the first photo is the main one. Images are validated from their bytes, resized, re-encoded (EXIF/GPS stripped) and served through expiring signed URLs.
- **Discovery** — swipe card deck (or Pass / Like buttons), photo pager, shared interests highlighted, approximate distance, full profile view. Only mutually compatible profiles are shown, never twice.
- **Matching** — like + like = match, with a match celebration; duplicate likes and duplicate matches are impossible, even with simultaneous likes.
- **Chat** — conversations per match, real-time messages, timestamps, read receipts, unread counts, infinite history, hide a conversation locally, unmatch.
- **Notifications** — in-app notifications for matches and messages, real-time toasts and badges.
- **Privacy** — pause your profile (hidden from discovery), hide your distance, clear your location. Exact coordinates are never stored or shared.
- **Safety** — block (removes the match and every access path) and report (also blocks), blocked users list with unblock.
- **Dark mode**, accessible labels, loading / empty / error states everywhere.

## Repository layout

```text
apps/mobile/        Expo client (iOS, Android, web)       → apps/mobile/README.md
services/api/       Go API                                → docs/ARCHITECTURE.md
  cmd/api/          API server (composition root)
  cmd/seed/         demo data (development only)
  internal/platform shared infrastructure (config, db, middleware, realtime, storage…)
  internal/features auth, profiles, photos, discovery, chat, safety, notifications
docs/API.md         HTTP + WebSocket API reference
docs/ARCHITECTURE.md architecture and technical decisions
e2e/                browser end-to-end test of the critical flow
docker-compose.yml  PostgreSQL + API
```

## Quick start (Docker)

Prerequisites: Docker, Node.js 20+.

```bash
cp .env.example .env
# set a strong secret in .env:
#   JWT_SECRET=$(openssl rand -hex 32)
docker compose up --build -d          # PostgreSQL + API on http://localhost:18080
curl http://localhost:18080/health    # {"status":"ok"}
```

Migrations run automatically when the API starts.

Optional demo profiles (development only, see [Demo data](#demo-data)):

```bash
docker compose exec api ./seed -like-user you@example.com
```

Start the app:

```bash
cd apps/mobile
npm ci
npm run web                # browser
npm run ios                # iOS simulator
npm run android            # Android emulator (uses http://10.0.2.2:18080 by default)
npm run start:phone        # physical phone: detects your LAN IP and sets EXPO_PUBLIC_API_URL
```

On a physical phone never use `localhost`: set `EXPO_PUBLIC_API_URL=http://<LAN_IP>:18080`
(`start:phone` does it for you) and make sure nothing else listens on port 18080.

## Running the API without Docker

Prerequisites: Go 1.24+, PostgreSQL 14+.

```bash
createdb app   # or any database you own
cd services/api
export APP_ENV=development
export DATABASE_URL='postgresql://app:app@localhost:5432/app?sslmode=disable'
export JWT_SECRET=$(openssl rand -hex 32)
export ALLOWED_ORIGINS=http://localhost:8081
export PORT=18080
go run ./cmd/api
```

## Environment variables

All variables are documented in [`.env.example`](.env.example).

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `DATABASE_URL` | yes | – | PostgreSQL connection string |
| `JWT_SECRET` | yes | – | ≥ 32 random characters; placeholder values are rejected. Also derives the keys for photo URLs and realtime tickets. |
| `APP_ENV` | no | `production` | `development` enables the demo seed and returns password-reset codes in the API response when SMTP is not configured |
| `PORT` | no | `8080` | HTTP port |
| `ALLOWED_ORIGINS` | no | – | Comma-separated CORS origins for the web client (native apps don't need it) |
| `UPLOAD_DIR` | no | `./data/uploads` | Photo storage directory (a Docker volume in Compose) |
| `TRUSTED_PROXIES` | no | – | Reverse proxies whose `X-Forwarded-For` is trusted (rate limiting by client IP) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | no | – | Email delivery for password reset codes |
| `EXPO_PUBLIC_API_URL` | client | `localhost:18080` in dev | API base URL baked into the app. Public by design: never put secrets in `EXPO_PUBLIC_*` |

Never commit `.env` files, keys or passwords (`.gitignore` already excludes them).

## Database and migrations

- Schema: [`services/api/internal/platform/db/migrations`](services/api/internal/platform/db/migrations).
- Migrations are embedded in the binary and applied at startup, once each, tracked in
  `schema_migrations` and serialized with a PostgreSQL advisory lock (safe with several replicas).
- To add a change, create the next numbered file (e.g. `002_add_prompts.sql`); never edit an applied migration.
- The interest catalog is reference data inserted by the initial migration.

> Upgrading from the old `go-react-saas` boilerplate: the schema was replaced. Start from an
> empty database (`docker compose down -v` drops the local volumes).

## Demo data

`cmd/seed` creates 24 demo profiles around `SEED_LATITUDE`/`SEED_LONGITUDE` (Paris by default):

- refuses to run unless `APP_ENV=development`;
- emails use the reserved `@demo.lueur.invalid` domain, accounts are flagged `is_demo`
  and shown with a **Demo** badge, bios start with `[Demo profile]`;
- photos are generated abstract gradients, never real faces;
- `-reset` deletes all demo accounts (and their files) first; `-like-user <email>` makes
  compatible demo profiles like your account so you can test matching immediately.

```bash
cd services/api
APP_ENV=development DATABASE_URL=... go run ./cmd/seed -reset -like-user you@example.com
```

Password for demo accounts: `LueurDemo2026` (override with `SEED_PASSWORD`).

## Tests and quality checks

```bash
# API: formatting, static checks, unit + integration tests, build
cd services/api
gofmt -l .                                   # must print nothing
go vet ./...
DATABASE_URL_TEST='postgresql://app:app@localhost:5432/app_test?sslmode=disable' go test -race ./...
go build ./cmd/api ./cmd/seed

# Mobile: types, lint, unit tests, production web build
cd apps/mobile
npm run typecheck
npm run lint
npm test
npm run build:web

# API smoke test of the whole flow against a running API
MOBILE_E2E_API_URL=http://localhost:18080 npm run e2e:smoke

# Browser E2E of the critical flow (two users, real UI) — see e2e/README.md
cd e2e && npm install && E2E_API_URL=http://localhost:18080 npm test
```

Integration tests (`services/api/cmd/api/main_integration_test.go`) need a disposable
PostgreSQL database in `DATABASE_URL_TEST` and are skipped without it. They cover
auth (registration, login, refresh rotation, logout, password reset, rate limiting),
profiles and photos, discovery eligibility, likes/passes/matches (including
concurrent likes), chat permissions, pagination, read receipts, realtime WebSocket
events, hide/unmatch, privacy, blocking, reporting and account deletion.

CI (`.github/workflows/ci.yml`) runs all of the above for the API and the app, then
builds the Docker image and checks `/health`.

## Deployment

1. Provision PostgreSQL and set `DATABASE_URL`, a strong `JWT_SECRET`, `APP_ENV=production`,
   `ALLOWED_ORIGINS` (web client origin), SMTP variables, and `TRUSTED_PROXIES` if behind a proxy.
2. Build and run `services/api/Dockerfile` (non-root image). Mount a persistent volume on
   `/data/uploads` — or implement `storage.Store` for S3-compatible storage when running
   several replicas.
3. Terminate TLS in front of the API (HTTPS + WSS). Realtime works across replicas through
   PostgreSQL `LISTEN/NOTIFY`; no sticky sessions needed.
4. Build the app with `EXPO_PUBLIC_API_URL=https://api.your-domain` using EAS Build
   (`eas build`) for the stores, or `npm run build:web` for a static web deployment.

## Main technical decisions

Short version (details in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)):

- **Kept the existing stack** (Go/Gin/pgx feature slices, Expo/React Query) and removed what
  contradicted a free dating product: Stripe billing, organizations/multi-tenancy, posts,
  comments, votes, the public user directory, Tamagui (unused).
- **Server is the source of truth**: age, preferences, eligibility, blocks and membership are
  checked in SQL for every request; the client never decides who can see or message whom.
- **Sessions are revocable instantly**: every request checks its session, so logout, password
  reset and account deletion cut access at once.
- **Location privacy by construction**: coordinates are coarsened to ~1 km before storage and
  distances are bucketed.
- **Matching is race-safe**: one swipe per pair, unique ordered match pair, per-pair advisory lock.
- **Ranking is pluggable** (`discovery.Ranker`) while eligibility stays in SQL.
- **Realtime** through WebSocket + PostgreSQL `LISTEN/NOTIFY`, with polling fallback in the app.
- **Web sessions are memory-only** (no refresh token in `localStorage`); native apps use the
  OS secure store.

## Known limitations

- Push notifications to the OS (APNs/FCM) are not wired yet; notifications are in-app and real
  time while the app is open.
- Photo storage is local disk; use a shared volume or an S3 implementation of `storage.Store`
  for multiple API replicas.
- Reports are stored for moderation (`reports` table, `status` column) but there is no
  moderator dashboard yet.
- Rate limits are per API instance (in memory).

## Additional documentation

- [docs/API.md](docs/API.md) — endpoints, payloads, realtime events
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — architecture and decisions
- [apps/mobile/README.md](apps/mobile/README.md) — client structure
- [CONTRIBUTING.md](CONTRIBUTING.md) · [CHANGELOG.md](CHANGELOG.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
