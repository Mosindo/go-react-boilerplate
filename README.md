# Lueur

**Lueur** is a free, modern dating app: create an account, build a profile with photos and interests, discover people nearby, like or pass, match when the interest is mutual, chat in real time — with blocking, reporting and account deletion built in.

It is **100 % free for its members**: no subscription, no paywall, no paid boosts, no artificial like limits, no ads. Even "who liked me" is free.

```
apps/mobile      Expo / React Native app (iOS, Android, web) — TypeScript
services/api     Go REST + WebSocket API — Gin, PostgreSQL (pgx), no ORM
docker-compose   PostgreSQL + API for local development
```

---

## Features

| Area | What members get |
| --- | --- |
| Account | Sign up (18+ confirmation), sign in, refresh-token sessions, password reset by e-mailed one-time code, password change, **permanent account deletion** |
| Onboarding | 5 steps: first name / birthdate / gender → who they want to meet (genders, age range, distance) → bio, city, up to 10 interests → 1–6 photos → optional approximate location |
| Profile | Edit everything later, photo manager (add, replace, set main, reorder, delete), pause visibility, hide distance |
| Discovery | Swipe deck (gestures **and** buttons), full profile view with photo carousel, mutual preference filtering, never shows a profile twice |
| Matching | Like / pass, a **match** only when both liked each other, "Likes" tab listing who liked you |
| Chat | Conversations created on match, real-time messages over WebSocket, timestamps, read receipts, unread counters, local conversation delete, unmatch |
| Safety | Block (everywhere, both ways), report (reason + details, also blocks), blocked-members list with unblock |
| Notifications | In-app notification centre and real-time banners for new matches, tab-bar badges (unread messages, likes received, notifications) |
| Privacy | Location is rounded to ~1 km **on the device** and again on the server; others only see a coarse distance ("under 5 km", then 5/10 km steps); photo metadata (EXIF/GPS) is stripped |
| UI | Original warm visual identity, automatic light/dark mode, loading / empty / error states, toasts, accessible controls, French copy |

---

## Tech stack

- **API**: Go 1.24, Gin, PostgreSQL 16, `pgxpool` (single shared pool), JWT HS256 access tokens + rotating refresh tokens, bcrypt, `gorilla/websocket`, `golang.org/x/image` (WebP decoding, high-quality resizing).
- **App**: Expo SDK 54, React Native 0.81, React 19, TypeScript (strict), React Navigation 6, TanStack Query 5, `expo-image`, `expo-image-picker`, `expo-image-manipulator`, `expo-location`, `expo-secure-store`.
- **Quality**: Go unit + integration tests against a real PostgreSQL, `node:test` unit tests, ESLint (`eslint-config-expo`), Prettier, Playwright browser E2E, GitHub Actions.

---

## Architecture

### API (`services/api`)

```
cmd/api/            HTTP server entry point (graceful shutdown)
cmd/seed/           Demo data generator (refuses to run in production)
internal/app/       Composition root: wires platform + features into one Gin engine
internal/platform/  Shared, domain-agnostic concerns
  config/           Environment loading & validation
  db/               pgxpool, embedded tracked migrations (schema_migrations)
  middleware/       Auth (JWT), CORS, security headers, request id/logs, rate limiting
  httpx/            Error envelope, binding, UUID/limit/cursor helpers
  apperr/           Business errors carrying their HTTP status/code
  storage/          Photo storage (local disk; interface ready for S3 & co.)
  media/            Signed, expiring photo URLs
  realtime/         WebSocket hub + single-use connection tickets
  mailer/           SMTP or development log mailer
internal/features/  One folder per domain: handler.go → service.go → repository.go (+ model.go, routes.go)
  auth  profiles  photos  discovery  matching  chat  safety  notifications  realtime
```

Rules: thin handlers, business rules in services, SQL only in repositories, one HTTP server, no ORM.

### App (`apps/mobile`)

```
App.tsx                  Providers: safe area, theme, React Query, auth, realtime, toasts
src/api/                 client.ts (the only place that calls fetch; auto refresh) + typed endpoints
src/state/               AuthProvider, RealtimeProvider, React Query keys & hooks
src/navigation/          Auth stack → onboarding → tabs (Découvrir, Likes, Messages, Profil) + modals
src/features/            auth, onboarding, discover, likes, chat, profile, notifications, safety
src/ui/                  Design-system components (Text, Button, TextField, Chip, Screen, states…)
src/theme/               Palette (light/dark), spacing, radii, ThemeProvider
src/lib/                 Pure validation & formatting helpers (+ unit tests)
e2e/web-flow.js          Playwright end-to-end journey
```

More details and the data model: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## Getting started

### Prerequisites

- Docker (with Compose) — or Go 1.24+ and PostgreSQL 16 to run the API natively
- Node.js **22.18+** and npm
- Expo Go on a phone, or an iOS simulator / Android emulator, or a browser

### 1. Configure

```bash
cp .env.example .env
# set a strong secret:
echo "JWT_SECRET=$(openssl rand -base64 48)" >> .env
```

### 2. Start PostgreSQL + API

```bash
docker compose up --build -d
curl http://localhost:18080/health        # {"status":"ok"}
```

Migrations run automatically at API start (each one once, inside a transaction, recorded in `schema_migrations`).

### 3. (Optional) Load demo profiles

```bash
docker compose exec api ./seed
# to test matching alone, make every demo member like your account:
docker compose exec api ./seed -like-email you@example.com
```

Demo members are flagged `is_demo`, use `@demo.lueur.invalid` e-mails, have abstract artwork instead of photos, carry a visible **"Profil de démonstration"** badge, and are **never shown when `APP_ENV=production`** (the seed also refuses to run there). Re-running the seed replaces them. Their password is `Demo12345` (override with `-password` or `SEED_PASSWORD`).

### 4. Start the app

```bash
cd apps/mobile
npm ci
npm run start          # then press i / a / w, or scan the QR code with Expo Go
```

The app talks to `EXPO_PUBLIC_API_URL`. Defaults in development: `http://localhost:18080` (iOS simulator, web) and `http://10.0.2.2:18080` (Android emulator).
**On a physical phone never use `localhost`**: run `npm run start:phone` (detects your LAN IP) or set `EXPO_PUBLIC_API_URL=http://<LAN_IP>:18080` (see `apps/mobile/.env.example`). For the web build, add its origin to `ALLOWED_ORIGINS`.

Password reset e-mails: without `SMTP_HOST`, the reset code is printed in the API logs in development (`docker compose logs api | grep mail_dev`).

### Running the API without Docker

```bash
cd services/api
export DATABASE_URL='postgresql://lueur:lueur@localhost:5432/lueur?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
go run ./cmd/api            # API on :8080 (set PORT=18080 to match the app default)
go run ./cmd/seed           # optional demo data
```

---

## Environment variables

### API

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `JWT_SECRET` | yes | — | HMAC key for access tokens (≥ 32 chars, placeholders rejected). Media URL signatures use a key derived from it. |
| `DATABASE_URL` | yes | — | PostgreSQL connection string |
| `APP_ENV` | no | `development` | `development`, `test` or `production` (hides demo profiles, release mode, no dev mail output) |
| `PORT` | no | `8080` | Listen port |
| `UPLOAD_DIR` | no | `./data/uploads` | Photo storage directory (a volume in Docker) |
| `ALLOWED_ORIGINS` | no | empty | Comma-separated CORS origins for browsers (native apps don't need it) |
| `TRUSTED_PROXIES` | no | empty | Proxies whose `X-Forwarded-For` is trusted for client IPs / rate limiting |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | for prod | — | Outgoing e-mail (password reset). `SMTP_FROM` required when `SMTP_HOST` is set |
| `SEED_PASSWORD` | no | `Demo12345` | Password of demo accounts created by `cmd/seed` |

Docker Compose additionally reads `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `API_HOST_PORT` (18080) and `POSTGRES_HOST_PORT` (5432).

### App

| Variable | Purpose |
| --- | --- |
| `EXPO_PUBLIC_API_URL` | Base URL of the API. Public by design: never put secrets in `EXPO_PUBLIC_*`. |

---

## Database

PostgreSQL schema (see `services/api/internal/platform/db/migrations`):

`users`, `sessions`, `password_reset_tokens`, `profiles`, `preferences`, `interests` (seeded catalogue), `user_interests`, `photos`, `swipes` (likes & passes), `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`, `reports`, `notifications`, plus `schema_migrations`.

Highlights: foreign keys with `ON DELETE CASCADE` (account deletion erases everything; reports are kept but anonymized with `SET NULL`), unique pairs (`swipes (from,to)`, ordered `matches (user_a < user_b)`), CHECK constraints on every enum/length/range, and indexes for every hot path (`users.email`, swipes received, messages per conversation, notifications per user, photos per user, discovery `(gender, birthdate)`…).

To add a migration, create `NNNN_description.sql` in the migrations folder; it is embedded in the binary and applied once at next start.

> Upgrading from the original `go-react-saas` boilerplate: the schema was rebuilt from scratch. The API refuses to start on a database that still holds the old, untracked schema; reset it with `docker compose down -v`.

---

## Tests & quality

```bash
# API: formatting, static checks, unit + integration tests, build
cd services/api
gofmt -l .                      # must print nothing
go vet ./...
DATABASE_URL_TEST='postgresql://lueur:lueur@localhost:5432/lueur_test?sslmode=disable' go test ./...
go build ./cmd/api ./cmd/seed
```

`DATABASE_URL_TEST` must point to a **disposable** database (it is truncated). Without it, integration tests are skipped and only unit tests run. The integration suite drives the real router over HTTP and WebSocket: auth lifecycle & refresh rotation, password reset & brute-force lock, profile/photo validation and ownership, discovery filtering, likes, matches (including **concurrent mutual likes → exactly one match**), chat permissions, pagination, read receipts, local delete, blocks, reports, unmatch, account deletion cascade and file cleanup, rate limiting, realtime tickets.

```bash
# App: formatting, lint, types, unit tests, web build
cd apps/mobile
npm run format:check
npm run lint
npm run typecheck
npm test
npm run build:web
```

```bash
# Browser end-to-end: sign up → onboarding with photo upload → discovery → like →
# like back → match → real-time chat both ways → read receipt → notifications →
# profile & preferences edits → report → block → unblock → delete account.
# Needs the API on an EMPTY database and a web build pointing to it.
cd apps/mobile
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
E2E_API_URL=http://localhost:18080 npm run e2e:web      # screenshots in e2e/artifacts/
```

(The API must allow the test origin: `ALLOWED_ORIGINS=http://localhost:8081`.) CI (`.github/workflows/ci.yml`) runs all of the above plus a Docker Compose health check on every push.

---

## Build & deployment

- **API**: `docker build services/api` produces a small Alpine image (non-root user, health check) containing `api` and `seed`. Run it with `APP_ENV=production`, a strong `JWT_SECRET`, `DATABASE_URL`, SMTP settings, a persistent volume for `UPLOAD_DIR`, behind a TLS-terminating reverse proxy (set `TRUSTED_PROXIES` to it). HSTS is sent automatically on HTTPS requests.
- **Scaling notes**: the realtime hub and the rate limiter are in-process. With several API replicas, put a broker behind `realtime.Publisher` (e.g. Postgres `LISTEN/NOTIFY` or Redis pub/sub), rate-limit at the gateway, and move photos to object storage by implementing `storage.Store`.
- **App**: build native binaries with EAS (`npx eas build`), setting `EXPO_PUBLIC_API_URL` to the public HTTPS API. `npm run build:web` exports a static web version to `dist/`.

---

## Key technical decisions

- **Kept and extended the existing foundations** (Go/Gin/pgx feature modules, Expo + React Query) rather than rewriting; removed what contradicts a free dating product (Stripe billing, multi-tenant organizations, posts/comments, user directory that exposed e-mails, metadata-only "files").
- **Tracked migrations** with an advisory lock instead of re-running every SQL file at each boot.
- **Matching is atomic**: swipe, reciprocal check, match, conversation and notifications are one transaction, serialized per pair with `pg_advisory_xact_lock` so simultaneous mutual likes cannot miss or duplicate a match.
- **Eligibility vs. ranking**: every hard rule (mutual gender/age preferences, distance, visibility, photos, already swiped, blocks both ways) lives in one SQL query; ordering is a pluggable `discovery.Ranker` (activity, proximity, shared interests, reciprocity) so the recommendation algorithm can evolve independently.
- **Chat authorization in SQL**: every chat query embeds the same access predicate (participant + active match + no block), so a member can never read or write someone else's conversation.
- **Photos**: content sniffing (JPEG/PNG/WebP), dimension & decompression-bomb limits, EXIF orientation applied, resized to 1600 px and re-encoded to JPEG (strips GPS metadata, neutralizes polyglots), stored under random names, served only through **signed URLs that expire** — and only handed to viewers already authorized to see the profile.
- **Location privacy**: rounded to ~1 km on the phone and on the server; only a rounded distance (and only if the member allows it) is ever returned.
- **Realtime**: one WebSocket per device, authenticated with a single-use 60-second ticket (tokens never appear in URLs), events patch React Query caches; reconnect with backoff and catch-up refetch, plus polling fallback in an open chat.
- **Report = report + block**, conversations close immediately; reports survive account deletion (anonymized) for moderation.
- **Abuse protection without product limits**: generous per-IP/per-user rate limits on credentials, swipes, messages, uploads, reports, location/preference changes, discovery and realtime tickets; access tokens are also checked against their session, so logout, password change/reset and deletion revoke access within seconds.
- **Web sessions are memory-only** (no refresh token in `localStorage`); native sessions use the OS keychain via `expo-secure-store`.
- **No push notifications yet**: in-app realtime notifications and badges cover the experience without a third-party push service; Expo push can be added on top of `notification.created` events.

---

## License & conduct

See [CONTRIBUTING.md](CONTRIBUTING.md) and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
