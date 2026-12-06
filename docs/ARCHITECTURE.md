# Lueur Architecture

This document explains how the repository is organized so developers and agents can navigate it and extend it without breaking its boundaries. Product-level documentation lives in the [README](../README.md).

## 1. Monorepo

- `services/api` — Go API (single Gin HTTP server, PostgreSQL through one shared `pgxpool`)
- `apps/mobile` — Expo app (iOS, Android, web) in TypeScript
- `scripts/` — quality gate (`qa.sh`, `qa.ps1`)
- `.github/workflows/ci.yml` — API tests with PostgreSQL, app checks, web build, Docker smoke and browser E2E

## 2. Backend

```text
services/api/
├─ cmd/api/main.go        config → DB → migrations → storage/mailer → app.NewRouter → HTTP server
├─ cmd/seed/main.go       demo data (refuses APP_ENV=production)
└─ internal/
   ├─ app/                composition root shared by the server, the seed and integration tests
   ├─ platform/
   │  ├─ config/          environment parsing and validation
   │  ├─ db/              pool, tracked migrations (schema_migrations + advisory lock)
   │  ├─ middleware/      auth (TokenValidator + RequireUser), rate limiting, security headers, CORS, logs
   │  ├─ httpx/           error payloads, pagination and UUID parsing helpers
   │  ├─ media/           HMAC-signed, expiring photo URLs
   │  ├─ storage/         Storage interface + local disk implementation
   │  ├─ mailer/          SMTP / development log / disabled
   │  ├─ realtime/        WebSocket hub, Publisher interface
   │  └─ logger/          structured, redacted handler logs
   └─ features/
      ├─ auth/            register, login, refresh, logout, me, password reset/change, account deletion
      ├─ profiles/        profile, preferences, coarse location, visibility, interests, public cards
      ├─ photos/          upload/replace/delete/reorder, image processing, signed media serving
      ├─ matching/        discovery deck, Ranker, like/pass, matches, unmatch
      ├─ chat/            conversations, messages, read state, local deletion
      ├─ notifications/   in-app notifications
      └─ moderation/      blocks and reports
```

Each feature keeps the same layers: `routes.go` (route table) → `handler.go` (HTTP binding, status codes, no SQL) → `service.go` (business rules, validation, events) → `repository.go` (explicit SQL) with `model.go` for types.

Cross-feature rules:

- Features depend on platform packages, never the reverse.
- `matching` and `chat` use `profiles.Service.Cards` to build public profile cards in three batched queries (no N+1).
- Transactions that must be atomic across tables live in one repository: a mutual like creates the swipe, the match, the conversation and its participants together; a block deletes the match in the same transaction.
- Services publish realtime events through `realtime.Publisher` and notifications through a small `Notifier` interface, so they stay testable and the transport can change.

### Request security pipeline

`Recovery → SecurityHeaders → CORS → RequestID → logs → [rate limit] → RequireUser → handler`.
`RequireUser` validates the HS256 signature, `exp`/`iat`, the `uid`/`sid` claims, then checks that the session is still active, so logout, password reset and account deletion take effect immediately.

### Data model highlights

- `swipes (swiper_id, target_id)` primary key: one decision per pair, never repeated.
- `matches (user_a_id < user_b_id)` unique: one match per pair; creation guarded by `pg_advisory_xact_lock` on the pair.
- `conversation_participants.last_read_at` drives unread counts and read receipts; `hidden_at` implements per-member deletion.
- Every user-owned row cascades on account deletion; `reports.reporter_id` is set to NULL so moderators keep the signal.

## 3. Frontend

```text
apps/mobile/src/
├─ api/          client.ts (fetch wrapper, single-flight token refresh, errors), endpoints.ts, types.ts
├─ auth/         AuthProvider (session lifecycle), tokenStore (SecureStore on native, memory on web)
├─ realtime/     RealtimeClient (reconnecting WebSocket) + RealtimeProvider (cache updates, toasts)
├─ hooks/        queries.ts: TanStack Query hooks + cache helpers
├─ navigation/   RootNavigator: auth stack → onboarding gate → tabs + stack screens
├─ features/     one folder per product area (screens and their components)
├─ ui/           design-system primitives
├─ theme/        palettes (dark/light), spacing, radii
└─ utils/        validation, formatting, labels (unit tested)
```

Rules:

- Screens never call `fetch`; they use hooks from `hooks/queries.ts` or functions from `api/endpoints.ts`.
- Server state lives in the TanStack Query cache; realtime events patch that cache (new message, read receipt, match removed) instead of duplicating state.
- The navigator decides the experience from two facts only: session status and `profile.isComplete`.
- Styles use theme tokens (`useTheme`) so dark and light modes stay consistent.

## 4. Extending

- New backend feature: add `internal/features/<name>` with the five files, register it in `internal/app/app.go`, add a numbered migration, and cover it in `internal/app/*_test.go`.
- Better recommendations: implement `matching.Ranker` (and, if needed, extra candidate signals in `matching.Repository.Candidates`).
- Object storage: implement `storage.Storage` (e.g. S3) and wire it in `cmd/api/main.go`.
- Several API instances: replace the in-memory hub fan-out and rate limiter with shared implementations.
