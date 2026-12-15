# Meetsme architecture

## Overview

```text
 Expo app (iOS / Android / Web)                       Go API (single Gin server)
 ┌──────────────────────────────┐   REST (JSON)   ┌────────────────────────────────┐
 │ features/* screens           │ ──────────────▶ │ features/*  handler → service   │
 │ React Query cache            │                 │                    → repository │──▶ PostgreSQL
 │ src/api (only network layer) │ ◀── WebSocket ─ │ platform/realtime hub           │
 └──────────────────────────────┘    events       │ platform/storage (photos)       │──▶ UPLOAD_DIR
                                                  └────────────────────────────────┘
```

## Backend (`services/api`)

```text
cmd/api/main.go            composition root (config, pool, migrations, router, graceful shutdown)
cmd/seed/main.go           demo data (refuses APP_ENV=production)
internal/platform/
  config/                  env parsing + validation (JWT secret strength, SMTP)
  db/                      pgxpool, tracked migrations (schema_migrations + advisory lock)
  middleware/              auth (HS256 + live session check), security headers, CORS, body limit, logging
  httpx/                   error envelope, pagination & UUID helpers
  ratelimit/               token-bucket limiter + Gin middleware (per IP / per user)
  storage/                 Storage interface + local disk implementation
  media/                   HMAC-signed, expiring media URLs
  imaging/                 upload sanitizing (sniff, size/dimension limits, re-encode)
  realtime/                in-process hub + single-use WebSocket tickets
  mailer/                  SMTP or development log mailer
  logger/                  structured logs with secret redaction
internal/features/
  auth/                    register, login, refresh rotation, logout, recovery, account deletion
  profiles/                profile, preferences, privacy, location, interests, public cards
  photos/                  upload / replace / delete / reorder, media serving
  matching/                discovery query, ranking, swipes, matches, unmatch
  chat/                    messages, read receipts, local hide
  safety/                  blocks, reports, auto-flagging
  notifications/           in-app notifications
  realtime/                ticket + WebSocket endpoint
```

Rules: handlers only bind/validate input and map errors; services hold business rules and orchestrate side effects (notifications, realtime events, file deletion); repositories own all SQL. Cross-feature needs go through small interfaces (`matching.CardLoader`, `chat.Notifier`, `realtime.Publisher`…) wired in `main.go`.

### Key flows

- **Discovery**: one SQL query selects mutually compatible profiles (gender and age preferences in both directions, visibility, moderation, at least one photo, not swiped, not blocked, within distance using a latitude bounding box + haversine). It returns a pool (3× the page) with ranking signals; `matching.Ranker` orders it; photos and interests are batch-loaded (no N+1).
- **Swipe → match**: in one transaction guarded by `pg_advisory_xact_lock(pair)`: insert swipe (`ON CONFLICT DO NOTHING` → 409 if repeated), check the reverse like, create the canonical match row + both `match_members`. Concurrent mutual likes yield exactly one match.
- **Chat**: every operation first resolves the caller's `match_members` row (404 otherwise). Messages are cursor-paginated (`created_at, id`). Sending bumps `matches.last_message_at`, advances the sender's read cursor and publishes `message.created` to both members.
- **Realtime**: `POST /realtime/ticket` (authenticated) → `GET /realtime?ticket=` upgrades. The hub drops slow consumers; clients reconnect with backoff and invalidate their REST caches on reconnect.

## Mobile (`apps/mobile/src`)

```text
api/            client.ts (timeouts, auto refresh, French error messages), endpoints.ts, queries.ts, types.ts
session/        SessionProvider: boot, sign-in/up/out, session-expired handling
realtime/       RealtimeProvider: WebSocket lifecycle → React Query cache updates + event subscriptions
navigation/     Auth stack | Onboarding | Main (tabs + stack screens)
features/       auth, onboarding, discovery (deck, profile detail, match modal, safety), matches, chat,
                notifications, profile (forms, photos, settings)
components/     design system primitives (Text, Button, TextField, Chip, Dialog, Stepper, Toast…)
domain/         pure validation/formatting rules + node:test unit tests
theme/          light/dark palettes, spacing, radii, typography
```

The root navigator chooses: booting → auth stack → onboarding (until the profile has details, preferences and a photo) → main app.

## Scaling notes

- Discovery uses B-tree indexes and a bounding box; past a few hundred thousand profiles move to PostGIS or geohash buckets and precomputed candidate queues.
- The realtime hub and rate limiters are per process. For multiple replicas, add a shared broker behind `realtime.Publisher` and a shared limiter store, or use sticky sessions for `/realtime`.
- Photos use the `storage.Storage` interface: an S3-compatible implementation can replace local disk without touching features.
