# Braise — Architecture

This document explains how the repository is organized so developers and AI agents can extend it without breaking its boundaries. The product overview, setup and decisions live in the [README](../README.md).

## 1. Repository layout

- `apps/mobile` — Expo / React Native client (iOS, Android, web build used for E2E)
- `services/api` — Go API (Gin + PostgreSQL)
- `docs/` — architecture and agent guides
- `docker-compose.yml` — PostgreSQL + API for local development
- `.github/workflows/ci.yml` — CI: Go tests on Postgres, mobile quality, API smoke, browser E2E, Docker image check

## 2. Backend

```text
services/api/
├─ cmd/api/main.go                 composition root: config, pool, migrations, wiring, graceful shutdown
├─ cmd/api/*_test.go               HTTP integration tests (real Postgres)
├─ cmd/seed/main.go                demo data (refused in production)
└─ internal/
   ├─ platform/                    shared, domain-agnostic concerns
   │  ├─ config/                   env parsing and validation
   │  ├─ db/                       pgxpool + versioned migrations (schema_migrations, advisory lock)
   │  ├─ errors/                   typed client-safe errors (Kind + stable code + message)
   │  ├─ httpx/                    error envelope, strict query/path parsing, auth context helpers
   │  ├─ middleware/               JWT + session check, rate limiting, CORS, security headers, logging
   │  ├─ storage/                  media storage interface (local disk) + HMAC signed URLs
   │  ├─ imaging/                  upload validation and JPEG re-encoding (EXIF stripped)
   │  ├─ geo/                      coordinate coarsening, distances, age
   │  ├─ mailer/                   SMTP mailer / development log mailer
   │  ├─ realtime/                 in-memory pub/sub hub + one-time WebSocket tickets
   │  ├─ handlers/                 /health
   │  └─ logger/                   structured, redacted logs
   └─ features/                    domain modules: handler.go → service.go → repository.go (+ model.go, routes.go)
      ├─ auth/                     register, login, refresh rotation, logout, recovery, password change, account deletion
      ├─ profiles/                 own profile, preferences, location, settings, interests, public cards
      ├─ photos/                   upload, replace, reorder, delete, signed media serving
      ├─ discovery/                candidate feed (filters + ranking score)
      ├─ matching/                 swipes, race-safe match creation, unmatch
      ├─ chat/                     conversations, messages, read receipts, local deletion
      ├─ safety/                   blocks, reports
      ├─ notifications/            stored notifications + realtime fan-out
      └─ realtime/                 ticket endpoint and WebSocket transport
```

### Rules

- One Gin engine, one HTTP server, one shared `pgxpool`.
- Handlers parse input and map errors; services hold business rules; SQL lives only in repositories.
- Features depend on each other through small interfaces declared by the consumer (e.g. `matching.ProfileService`, `chat.Notifier`), wired in `main.go`.
- Services return `platformerrors.Error` values; `httpx.Fail` maps their kind to a status and writes `{"error","code"}`. Unknown errors become a logged 500 with a generic message.
- Every list endpoint is paginated (cursor `before=<id>`, bounded `limit`) and loads related data in batches (no N+1): e.g. `profiles.Service.Cards` loads any number of cards with two queries.

### Request lifecycle

1. Global middlewares: recovery, security headers, CORS, request id, metrics, structured log.
2. Route guards: `RequireUser` (strict HS256 validation, then `sessions` lookup so revocation is immediate) and per-route rate limiters (per IP for anonymous routes, per user otherwise).
3. Handler → service → repository; responses are JSON, errors use the shared envelope.

### Key flows

- **Swipe** (`matching/repository.go`): one transaction with a pair-level advisory lock; checks the target is visible and not blocked, inserts the swipe (primary key prevents duplicates), and on a reciprocal like creates the match, its conversation and both participants. After commit: realtime `match.new` to both members and stored notifications.
- **Discovery** (`discovery/repository.go`): mutual hard filters (genders, age ranges, distance within both radii with a bounding-box prefilter, discoverable + has photo, not swiped, no block) then a score (liked-me, shared interests, activity, proximity). Excluded ids from the client queue avoid duplicates without offsets.
- **Chat** (`chat/`): `Participants` is the authorization gate of every operation (non-members get 404). Sends are idempotent on `(sender, clientMessageId)`; reading updates `last_read_at` and publishes `conversation.read` to the other member; local deletion sets `cleared_at`.
- **Block / report** (`safety/`): inserting a block deletes the pair's match, which cascades to the conversation and messages; reports also block.
- **Account deletion** (`auth/`): password re-check, cascading delete, photo files removed from storage, live sockets closed.

## 3. Database

Migrations: `services/api/internal/platform/db/migrations/NNN_name.sql`, applied once each, in order, inside a transaction. Add new files; never edit an applied migration.

Core tables: `users`, `sessions`, `password_reset_tokens`, `profiles`, `preferences`, `interests`, `user_interests`, `photos`, `swipes`, `matches`, `conversations`, `conversation_participants`, `messages`, `blocks`, `reports`, `notifications`.

Hot-path indexes: `users(email)` unique, `sessions(token_hash)` unique, `profiles(gender, birthdate)` and `profiles(latitude, longitude)` partial on discoverable, `preferences` GIN on `interested_in`, `swipes(target_id, swiper_id) WHERE action='like'`, `matches(user_low_id, user_high_id)` unique, `conversation_participants(conversation_id, user_id)` PK and `(user_id, conversation_id)`, `messages(conversation_id, created_at DESC, id DESC)`, `notifications(user_id, created_at DESC, id DESC)` + unread partial index, `photos(user_id, position)` unique.

## 4. Mobile

```text
apps/mobile/src/
├─ api/          config (API URL, media URL resolution), session store, HTTP client, typed endpoints, types
├─ hooks/        AuthProvider/useAuth, React Query client and keys, data hooks, cache helpers
├─ realtime/     RealtimeProvider (WebSocket lifecycle, reconnect with backoff) and an event bus
├─ navigation/   RootNavigator (auth stack / onboarding / tabs + modal screens), onboarding gate, route types
├─ screens/      auth, onboarding, discover, chat, notifications, profile, safety
├─ components/   forms shared by onboarding and profile editing
├─ ui/           design-system primitives, toasts and confirm dialogs (cross-platform)
├─ theme/        design tokens
└─ utils/        formatting, validation, media helpers, ids
```

### Rules

- UI code never calls `fetch`: everything goes through `src/api/endpoints.ts` → `src/api/client.ts`.
- The client attaches the access token, refreshes it once on 401 (single flight shared by concurrent requests) and signs the user out if the refresh fails.
- Server state lives in React Query. Realtime events update the cache (`upsertMessage`, read receipts) or invalidate lists; on reconnect, lists are refetched to catch up. Messages poll every 10 s only when the socket is down.
- The API speaks English with stable `code`s; `errorMessage()` maps codes to French copy.
- Colors, spacing and typography come from `theme/tokens.ts` only.

## 5. Testing strategy

- Go unit tests next to the code; HTTP integration tests in `cmd/api` against a real database (`DATABASE_URL_TEST`).
- Jest unit tests for client-side logic (`*.test.ts` in `src/`).
- `apps/mobile/scripts/e2e-smoke.js`: API critical path. `apps/mobile/e2e/web/critical-flow.js`: Playwright on the web build. `apps/mobile/e2e/maestro/critical-flow.yaml`: native flow.

## 6. Extending

1. Backend feature: create `internal/features/<name>/{model,repository,service,handler,routes}.go`, a migration if needed, wire it in `cmd/api/main.go`, add integration tests.
2. Mobile: add endpoints in `src/api/endpoints.ts`, types in `src/api/types.ts`, a hook in `src/hooks/queries.ts`, then the screen and its route in `navigation/`.
3. Scaling realtime/storage: implement `realtime.Publisher` (LISTEN/NOTIFY, Redis) or `storage.Storage` (object store) — features do not change.
