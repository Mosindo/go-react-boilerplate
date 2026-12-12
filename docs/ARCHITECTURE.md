# Lueur architecture

Lueur is a free dating app built as a monorepo:

```text
apps/mobile      Expo / React Native client (iOS, Android, web)
services/api     Go API (Gin, pgx, PostgreSQL)
docs/            API reference and architecture notes
e2e/             Browser end-to-end test of the critical flow (web build)
```

## Backend

```text
services/api/
├─ cmd/api/            composition root (config, DB, migrations, router, graceful shutdown)
├─ cmd/seed/           development-only demo data
└─ internal/
   ├─ platform/        cross-cutting infrastructure
   │  ├─ config/       environment variables
   │  ├─ db/           pgxpool + tracked, advisory-locked SQL migrations
   │  ├─ httpx/        error body, param parsing, auth context helpers
   │  ├─ middleware/   JWT auth + session check, CORS, security headers, rate limiting, logging
   │  ├─ realtime/     WebSocket hub, signed tickets, PostgreSQL LISTEN/NOTIFY fan-out
   │  ├─ storage/      object storage interface (local disk implementation)
   │  ├─ mailer/       SMTP or no-op mailer
   │  ├─ geo/          location privacy rules (coarsening, distance buckets)
   │  ├─ handlers/     /health
   │  └─ logger/       structured logs with secret redaction
   └─ features/        one vertical slice per domain
      ├─ auth/          register, login, refresh rotation, logout, password reset, account deletion
      ├─ profiles/      profile, preferences, privacy, location, interests, public profile view
      ├─ photos/        upload pipeline, reorder/replace/delete, signed media URLs
      ├─ discovery/     candidate selection (SQL) + ranking (Go) + swipes/matches
      ├─ chat/          matches list, messages, read receipts, hide, unmatch
      ├─ safety/        blocks and reports
      └─ notifications/ in-app notifications (server-created only)
```

Each feature keeps the same layering: `routes.go → handler.go → service.go →
repository.go`, with types in `model.go`. Handlers only bind/validate HTTP
input and map errors; business rules live in services; SQL lives only in
repositories (no ORM). Features depend on each other only downward:
`discovery → chat, profiles → photos`, and every feature can use
`notifications` helpers to create notifications inside its own transaction.

### Key decisions

| Topic | Decision |
| --- | --- |
| Free product | No billing code at all. Rate limits exist only as abuse protection, far above human usage. |
| Sessions | 15-minute HS256 access tokens + rotating refresh tokens stored hashed. Every authenticated request checks that the session is still active, so logout, password reset and account deletion revoke access immediately. |
| Matching | `swipes` has one row per (swiper, target), so likes cannot repeat and processed profiles never reappear. A match is created only when the reciprocal like exists, inside a transaction holding a per-pair advisory lock (two simultaneous likes produce exactly one match). `matches (user_low < user_high)` is unique per pair. |
| Eligibility vs ranking | Hard rules (visibility, photo, blocks, mutual gender and age preferences, mutual distance) are enforced in SQL. Ordering is delegated to a `Ranker` interface (`ScoreRanker`: activity, shared interests, proximity, "liked you" boost, jitter), so the algorithm can evolve without touching eligibility. |
| Location privacy | Coordinates are rounded to 2 decimals (~1 km) before storage, never returned by the API, and distances are shown in coarse buckets (1 km under 10 km, 5 km under 50 km, 10 km beyond). Users can hide their distance or clear their location. |
| Photos | Content type is detected from bytes, dimensions are checked before decoding (decompression bombs), JPEG EXIF orientation is applied, images are resized to 1600 px and re-encoded as JPEG (strips EXIF/GPS and polyglot payloads). Files get random server-side keys. URLs are HMAC-signed and expire, so `<Image>` can load them without exposing bearer tokens or making photos public. |
| Chat | A conversation is a match. Messages use keyset pagination; read receipts come from each member's `last_read_at`; "delete conversation" hides it locally (`hidden_at`) until a new message arrives; unmatching or blocking deletes the match and its messages for both users. |
| Realtime | `POST /realtime/ticket` returns a 30 s single-use HMAC ticket, then the client opens `GET /realtime?ticket=…` (WebSocket). Events go through PostgreSQL `NOTIFY`, so several API instances can serve clients. Clients fall back to polling while disconnected. |
| Moderation | Blocking is bidirectional for visibility and messaging. Reporting stores the report (kept even if accounts are deleted) and blocks automatically. |
| Account deletion | Requires the password; deletes the user row (cascades to every personal table), removes photo files from storage, notifies former matches and closes WebSocket connections. |
| Migrations | Embedded SQL files applied once each, tracked in `schema_migrations`, serialized with `pg_advisory_lock`. |

### Database

Tables: `users`, `sessions`, `password_resets`, `profiles`, `preferences`,
`photos`, `interests`, `user_interests`, `swipes`, `matches`,
`conversation_members`, `messages`, `blocks`, `reports`, `notifications`.
See `services/api/internal/platform/db/migrations/001_init.sql` for the
constraints (age, gender and preference checks, unique pairs, cascades) and
indexes (`users.email`, `messages (match_id, created_at)`,
`notifications (user_id, created_at)`, discovery and swipe lookups…).

## Mobile app

See `apps/mobile/README.md` for the client structure. In short: screens never
call `fetch`; they use typed modules in `src/api/*` through a single client
that injects the access token, refreshes it on 401 and normalises errors.
Server state lives in React Query; realtime events update the query cache.
