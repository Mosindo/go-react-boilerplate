# Hearth — Architecture

This document explains how the repository is organised so contributors (humans and AI agents) can extend it
without breaking its boundaries. Product-level documentation lives in the [README](../README.md).

## 1. Monorepo

| Path | Role |
| --- | --- |
| `services/api` | Go API (single Gin HTTP server, PostgreSQL, WebSocket hub) |
| `apps/mobile` | Expo client for iOS, Android and web |
| `docker-compose.yml` | Postgres + API for local development |
| `scripts/` | Local quality gates (`qa.sh`, `qa-lite.ps1`) |
| `.github/workflows/ci.yml` | Backend, mobile, end-to-end and Docker jobs |

## 2. Backend

```text
services/api/
├─ cmd/api/main.go              composition root: config, pool, migrations, wiring, rate limits, graceful shutdown
├─ cmd/api/main_integration_test.go   full HTTP + WebSocket scenarios against Postgres
├─ cmd/seed/main.go             demo data (flagged, refused in production)
└─ internal/
   ├─ platform/
   │  ├─ config/      env parsing and validation (JWT secret strength, SMTP, proxies)
   │  ├─ db/          pgxpool connection + embedded, tracked, advisory-locked migrations
   │  ├─ middleware/  RequireUser (strict HS256), CORS, security headers, request id/log/metrics, rate limiting
   │  ├─ httpx/       error envelope {error, code}, UUID params, bounded limit/offset, time cursors, body limits
   │  ├─ logger/      structured logs with secret redaction
   │  ├─ storage/     Storage interface + local disk implementation (atomic writes, key validation)
   │  ├─ media/       HMAC-signed, expiring photo URLs (key derived from JWT_SECRET)
   │  ├─ realtime/    Hub (per-user fan-out) + /ws handler; features depend on the Publisher interface
   │  └─ mailer/      Mailer interface, SMTP and development log implementations
   └─ features/
      ├─ auth/          register, login, refresh rotation, logout, recovery codes, account deletion
      ├─ profiles/      profile, preferences, coarse location, privacy, interests, public cards (batch, no N+1)
      ├─ photos/        upload/replace/delete/reorder, image sanitisation, signed serving
      ├─ matching/      discovery (SQL filter + Ranker), likes/passes, race-free matches, likes received, unmatch
      ├─ chat/          match-gated conversations, cursor pagination, read receipts, realtime events
      ├─ safety/        blocks and reports (report = block + record)
      └─ notifications/ in-app notifications pushed in realtime
```

### Rules

- One HTTP server (Gin). No `net/http` handlers mixed in; `http.Server` only hosts the Gin engine for timeouts and
  graceful shutdown.
- `handler → service → repository`. Handlers parse/validate transport input and map errors; services own business
  rules; repositories own SQL. No SQL outside repositories (the seed command reuses services).
- Cross-feature collaboration goes through small interfaces declared by the consumer (e.g. `matching.CardRenderer`,
  `auth.MediaCleaner`, `realtime.Publisher`).
- Some read queries join tables owned by another feature (e.g. discovery reads `blocks`, `photos`) to keep hot
  paths in a single SQL round-trip. Writes always stay in the owning feature.
- Every list endpoint is paginated and bounded; batch loaders (`profiles.Cards`, `photos.ViewsForUsers`) keep
  page rendering at a constant number of queries.

### Key flows

**Like / match** (`matching.PGRepository.Decide`)
1. `pg_advisory_xact_lock(hash(pair))` serialises both directions of a pair.
2. Eligibility: liker has profile + photo; target exists, has a photo, is discoverable or already liked the liker;
   no block either way.
3. `INSERT INTO likes ... ON CONFLICT DO NOTHING` — a repeated decision is answered idempotently.
4. Reciprocal like ⇒ conversation (`direct_key = match:<a>:<b>`) + participants + `matches` row (ordered pair, unique).
5. After commit the service notifies both users and publishes `match.created`.

**Discovery** (`matching.Service.Discover`)
1. `Readiness` tells the client what is missing (profile, preferences, photo, location).
2. `CandidatePool` (≤ 200 rows) applies mutual compatibility filters with a latitude bounding box and the
   `distance_km` SQL function.
3. `Ranker.Rank` orders candidates; the first `limit` are rendered as cards.

**Chat access** (`chat.PGRepository.Access`) succeeds only for the two members of an existing match. Unmatch, block,
report and account deletion delete the conversation, which revokes access immediately and cascades messages.

**Realtime**: clients open `/ws`, send `{"type":"auth","token":...}` within 10 s, then receive events. Slow
consumers are dropped, at most 5 connections per user, ping/pong keep-alive, and `DisconnectUser` is called on
account deletion and password reset.

### Database

Migrations live in `internal/platform/db/migrations` and are applied in order at startup, each in a transaction,
recorded in `schema_migrations`, under a global advisory lock. Never edit an applied migration; add a new file.

## 3. Mobile

```text
apps/mobile/src/
├─ api/         config (base URL, media/ws URLs), client (timeouts, French error copy, single-flight refresh),
│               endpoints (typed), queryClient (keys, retry policy)
├─ store/       session persistence (SecureStore; localStorage on web)
├─ state/       React Query hooks per domain + session + match celebration store
├─ realtime/    WebSocket connection → cache updates
├─ navigation/  Auth stack / onboarding / tabs + stack, typed params, navigation ref
├─ features/    one folder per product area (screens + feature components)
├─ ui/          design-system primitives (Text, Button, TextField, Chip, Sheet, Toast, States…)
├─ theme/       palettes (light/dark), typography, spacing, makeStyles
└─ lib/         pure helpers (validation, formatting, image picking/compression, location)
```

Rules:

- UI code never calls `fetch`: it uses `state/*` hooks, which use `api/endpoints`, which use `api/client`.
- Server state lives in React Query; local UI state stays in components. Realtime events update or invalidate
  the relevant queries instead of keeping a parallel store.
- Every screen handles loading, error and empty states. User-facing copy is French; code and comments are English.
- Colors come from the theme (`useTheme` / `makeStyles`) so light and dark modes stay consistent.

## 4. Quality gates

| Layer | Checks |
| --- | --- |
| Go | `gofmt`, `go vet`, unit tests, integration tests (`DATABASE_URL_TEST`), build of `api` and `seed` |
| Mobile | `tsc --noEmit`, `expo lint`, Jest (unit + component), web build |
| End-to-end | `scripts/e2e-api.mjs` (API), `e2e/web/critical-flow.mjs` (Playwright, two real users), Maestro flow for devices |
| Container | Docker build + `/health` check |

## 5. Extending

1. Add a migration.
2. Create `internal/features/<name>/{model,repository,service,handler,routes}.go`.
3. Declare the interfaces you need from other features in your package; wire them in `cmd/api/main.go`.
4. Add unit tests for business rules and an integration scenario in `cmd/api/main_integration_test.go`.
5. On mobile: endpoint in `api/endpoints.ts`, hook in `state/`, screen in `features/`, route in `navigation/`.
