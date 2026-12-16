# Meetsme architecture

This document describes how the Meetsme repository is organised so developers and AI agents can navigate it, respect its boundaries and extend it safely.

## 1. Monorepo layout

- `services/api` — Go API (single Gin HTTP server, PostgreSQL)
- `apps/mobile` — Expo / React Native client (iOS, Android, web)
- `docker-compose.yml` — PostgreSQL + API for local development
- `scripts/qa.sh` — full quality gate
- `docs/` — this document and agent guidelines

## 2. Backend

```text
services/api/
├─ cmd/api/main.go             composition root: config, DB pool, migrations, wiring, graceful shutdown
├─ cmd/api/integration_test.go end-to-end HTTP + WebSocket tests on a real database
├─ cmd/seed/main.go            demo data (refuses to run in production)
└─ internal/
   ├─ platform/                cross-cutting concerns, no business rules
   │  ├─ config/               environment loading and validation
   │  ├─ db/                   pgxpool connection + tracked, embedded SQL migrations
   │  ├─ middleware/           security headers, CORS, request id/logging/metrics, body limit, RequireUser
   │  ├─ httpx/                error envelope, pagination parsing, UUID validation
   │  ├─ ratelimit/            in-memory fixed-window limiter (per process)
   │  ├─ geo/                  coordinate rounding, distances, approximate display
   │  ├─ media/                photo storage, upload sanitising, signed URLs
   │  ├─ mailer/               SMTP / development log mailer
   │  ├─ realtime/             WebSocket hub + PostgreSQL LISTEN/NOTIFY broker
   │  ├─ logger/               structured, redacted logs
   │  └─ handlers/             /health
   └─ features/                one folder per domain
      ├─ auth/                 accounts, sessions, recovery, password change, account deletion
      ├─ profiles/             own profile, preferences, privacy, location, interests, public cards
      ├─ photos/               upload, replace, delete, reorder, signed media serving
      ├─ discovery/            candidate selection and ranking (Recommender)
      ├─ matching/             likes/passes, matches, unmatch
      ├─ chat/                 match-scoped messages, read receipts
      ├─ safety/               blocks and reports
      ├─ notifications/        server-generated in-app notifications
      └─ realtime/             WebSocket ticket + endpoint
```

Every feature contains `handler.go` (HTTP binding and status mapping), `service.go` (business rules), `repository.go` (SQL only), `model.go` and `routes.go` (+ tests). Handlers never contain SQL; services never touch Gin.

### Cross-feature collaboration

Features depend on small interfaces rather than on each other's internals:

- `matching` and `chat` call a `Notifier` (implemented by `notifications.Service`) and a `realtime.Publisher`.
- `discovery` uses a `CardHydrator` (implemented by `profiles.Service`) to load photos and interests in batch (no N+1).
- `auth.Service` receives `DeletionHook`s (`photos` removes files, `matching` notifies former matches, the hub closes sockets) so account deletion stays in one place.
- `middleware.RequireUser` uses a `SessionValidator` (implemented by `auth.Service`).

### Request lifecycle

1. Global middleware: recovery, security headers, CORS, request id, metrics, logging, 1 MiB body limit (uploads have their own limit).
2. `RequireUser` validates the HS256 JWT (algorithm pinned, expiry required, no audience) and checks the session is still active.
3. Route-level rate limits on sensitive endpoints (auth, recovery, swipes, messages, uploads, reports).
4. Handler → service → repository; errors are mapped to `{ "error": "...", "code": "..." }`.

### Data model and invariants

- `swipes (swiper_id, target_id)` primary key: one decision per pair, repeated swipes are idempotent.
- `matches` stores the pair ordered (`user_a_id < user_b_id`) with a unique constraint; creation runs under a transaction-scoped advisory lock on the pair.
- `messages` belong to a match; membership is checked on every chat operation (non-members get 404).
- `blocks` are checked by discovery, profile cards and swipes; blocking deletes the match.
- Personal data cascades on account deletion; `reports` keep moderation history (`ON DELETE SET NULL`).
- Coordinates are stored rounded (~1 km) and never returned.

### Realtime

Clients obtain a 60-second ticket (`POST /realtime/ticket`) and open `GET /realtime?ticket=…`. Services publish events through `pg_notify`; every API instance listens and forwards to its local sockets. Events: `message.created`, `messages.read`, `match.created`, `match.removed`, `notification.created`.

## 3. Mobile app

```text
apps/mobile/src/
├─ api/         client.ts (single fetch wrapper, token refresh), endpoints.ts, session.ts, types.ts
├─ state/       AuthProvider, queryClient + query keys, RealtimeProvider, onboarding flag
├─ navigation/  RootNavigator (auth → onboarding → tabs + stack), types, navigationRef
├─ features/    auth, onboarding, discovery, matches, profile, notifications, safety
├─ ui/          themed primitives
├─ theme/       light/dark tokens + ThemeProvider
└─ lib/         validation, formatting, labels
```

Rules:

- UI code never calls `fetch` for API access: everything goes through `src/api` (the photo picker only converts a local blob URI on web).
- Server state lives in React Query; realtime events update the cache in place (`features/matches/cache.ts`) and a reconnection refetches everything.
- Tokens are stored with `expo-secure-store` on native, in memory on web.
- Secrets never live in the app: only `EXPO_PUBLIC_API_URL` is configured.

## 4. Testing strategy

- Go unit tests next to the code they cover (validation, media, geo, rate limit, tickets…).
- `cmd/api/integration_test.go` drives the real router against PostgreSQL (`DATABASE_URL_TEST`, truncated by the tests).
- Jest for pure frontend logic; ESLint and `tsc` as static gates.
- `apps/mobile/e2e/api-smoke.js` (API journey) and `apps/mobile/e2e/web-critical-flow.js` (Playwright on the web build).

## 5. Extending

- New domain: add `internal/features/<name>/` with the five files, wire it in `setupRouter`, add a migration `NNN_<name>.sql`.
- New cross-cutting concern: `internal/platform/`.
- Better recommendations: implement `discovery.Recommender`.
- Object storage: replace `platform/media.Storage` (Save / Path / Delete).
