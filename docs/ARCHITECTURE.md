# Lueur — Architecture

This document explains how the repository is organized so developers and AI agents can navigate it quickly and
extend it without breaking its boundaries. Product-level documentation lives in the [README](../README.md); the
endpoint reference is in [API.md](API.md).

## Overview

```text
apps/mobile      Expo client (iOS, Android, web) — TypeScript, React Navigation, TanStack Query
services/api     Go API — Gin, PostgreSQL (pgxpool), explicit SQL, WebSocket hub
docker-compose   Postgres + API for local runs
scripts/qa.*     Full quality gate (also run by CI)
```

One HTTP server (Gin) serves REST endpoints, signed photo downloads and the `/realtime` WebSocket. One shared
`pgxpool` is created at startup; there is never a connection per request.

## Backend

### Layout

```text
services/api/
  cmd/api/main.go              composition root: config, pool, migrations, storage, hub, routes
  cmd/api/*_integration_test.go  HTTP-level tests against PostgreSQL
  cmd/seed/                    demo data (refuses APP_ENV=production)
  internal/platform/           cross-cutting concerns, no business rules
    config/      environment loading and validation
    db/          pool, embedded migrations (tracked, advisory-locked)
    middleware/  security headers, CORS, request id, logging, JWT + session validation
    httpx/       UUID/pagination helpers, error envelope
    ratelimit/   in-memory token bucket + Gin middleware
    storage/     Storage interface + local disk implementation
    media/       HMAC-signed, expiring photo URLs
    realtime/    WebSocket hub, single-use tickets, Publisher interface
    mailer/      SMTP / log / no-op mailers
    logger/      structured handler logs with secret redaction
    handlers/    /health
  internal/features/           one folder per domain
    auth/          register, login, refresh, logout, me, password reset/change, account deletion
    profiles/      profile, preferences, privacy, coarse location, interests, public cards
    photos/        upload (validation + re-encoding), reorder, replace, delete, signed serving
    matching/      discovery (Recommender), swipes, atomic match creation, unmatch
    safety/        blocks and reports
    chat/          match-gated conversations, read receipts, local clearing
    notifications/ in-app notifications + realtime push
```

### Rules

- Each feature exposes `handler.go` (HTTP only), `service.go` (business rules), `repository.go` (SQL only),
  `model.go` (types, request/response DTOs) and `routes.go`. Pure rule helpers may live next to them (e.g.
  `profiles/rules.go`, `photos/image.go`).
- Handlers never contain SQL; repositories never contain HTTP concerns.
- Features depend on each other through **small interfaces declared by the consumer** (e.g.
  `matching.CardProvider`, `matching.Notifier`, `safety.MatchEnder`, `auth.DataPurger`), wired in `main.go`.
- Read models may join other features' tables in SQL to avoid N+1 queries (e.g. the conversation list joins
  profiles and photos). Writes to another feature's tables only happen inside a single business transaction
  (e.g. match creation creates the conversation; unmatch deletes it).
- Every list endpoint is paginated and bounded; every identifier is validated; every text input is trimmed,
  stripped of control characters and length-checked server-side.

### Key flows

**Swipe → match.** `POST /swipes` runs one transaction: `pg_advisory_xact_lock(hash(pair))`, target availability
check (profile visible, has photos, no block), `INSERT … ON CONFLICT DO NOTHING` into `swipes` (409 when already
answered), reciprocal-like check, then conversation + participants + `matches` row (`user_a_id < user_b_id`,
unique). After commit the service hydrates both cards, publishes `match.created` to both members and stores a
`match` notification for the member who liked first.

**Discovery.** `PGRepository.Candidates` applies hard filters (mutual gender and age preferences, mutual
distance with a latitude bounding box, visibility, ≥ 1 photo, not answered, no block) and orders by a documented
score. It implements the `Recommender` interface so a different engine can be plugged in. Cards are then built in
three batched queries (profiles, interests, photos), independent of page size.

**Chat.** All chat endpoints first resolve the conversation through the active, non-blocked match
(`ConversationID`), so a non-member can never read or write. Unread counts use `last_read_at` and `cleared_at`;
read receipts expose the other participant's `last_read_at`.

**Photos.** Upload → content sniffing → `DecodeConfig` bounds → decode → resize (≤ 1600 px) → JPEG re-encode
(metadata stripped) → `storage.Put` with a random key → row insert under a profile row lock (6-photo cap). URLs are
signed per viewer request (`media.Signer`) and expire; `/photos/:id` only verifies the signature.

**Sessions.** Access tokens (15 min) carry `uid`, `oid`, `sid`. `RequireUser` validates the JWT strictly and then
checks the session row (`SessionActive`), so revocation is immediate. Refresh tokens are random, stored as SHA-256
and rotated on every refresh.

**Realtime.** `POST /realtime/ticket` (authenticated) returns a 30-second single-use ticket; `GET
/realtime?ticket=` upgrades to WebSocket. Events: `ready`, `message.created`, `message.read`, `match.created`,
`match.ended`, `notification.created`. The hub is in-memory (single instance); see README for scaling.

### Database

Migrations are embedded SQL files applied in lexical order at startup, recorded in `schema_migrations`, and
serialized with an advisory lock. Files `001`–`012` come from the original boilerplate (users, sessions,
conversations, messages, notifications, organizations); `014` drops the legacy billing/forum/files tables; `015`
adds profiles, preferences, interests and photos (+ `distance_km` SQL function); `016` adds swipes, matches, blocks,
reports, per-participant clearing and password resets.

## Frontend

```text
apps/mobile/src/
  api/          client.ts (base URL, timeout, single-flight token refresh, error translation, multipart)
                + auth, profile, matching, chat, notifications, safety, realtime, types
  hooks/        queryClient (keys), useAuth (session context), queries (React Query), useSafetyActions
  realtime/     RealtimeProvider: ticket → WebSocket, exponential backoff, cache updates, match dedupe
  navigation/   RootNavigator: Auth stack | Onboarding | App stack (tabs + detail screens), MatchModal
  screens/      auth/, onboarding/, discover/ (deck store + swipe card), chats/, notifications/, me/, profile/
  components/   photo grid/carousel, profile details, pickers, birthdate input, match modal, report dialog
  shared/ui     design tokens and primitives (Text, Button, Input, Chip, Card, Avatar, Screen, states…)
  shared/feedback toast store + Toaster
  store/        token store (SecureStore on native, memory on web) observable with useSyncExternalStore
  utils/        validation (mirrors server rules), formatting, image pick + compression
```

Rules:

- Screens never call `fetch`: they use `src/api/*` through React Query hooks or mutations.
- Server state lives in React Query; the only client stores are the token store, the toast store and the
  discovery deck (shared between the Discover tab and the full-profile screen).
- Realtime events update caches directly (messages, read receipts) or invalidate them (conversations,
  notifications). When the socket is down, conversations and threads fall back to polling.
- Client validation mirrors server rules for instant feedback; the server stays authoritative.
- Accessibility: labelled controls, roles/states, adjustable steppers, live regions for errors and toasts, swipe
  actions duplicated by buttons.

## Testing strategy

| Level | Where |
| --- | --- |
| Unit (Go) | `*_test.go` next to the code: profile/age/preference rules, distances, image processing, signer, rate limiter, storage, matching service (fakes), realtime tickets, auth helpers |
| Integration (Go) | `cmd/api/main_integration_test.go`: full HTTP stack on PostgreSQL, including concurrency, permissions, blocking, reports, recovery, deletion, WebSocket |
| Unit (TS) | `src/utils/__tests__` with Jest |
| API smoke | `apps/mobile/scripts/e2e-smoke.js` |
| Browser E2E | `apps/mobile/e2e/web/critical-flow.js` (Playwright, web build) |
