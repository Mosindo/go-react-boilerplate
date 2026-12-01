# Accord Architecture

Accord is a free dating application: a Go API (`services/api`) and an Expo
React Native client (`apps/mobile`, which also builds for the web).

## 1. Repository layout

| Path | Purpose |
|---|---|
| `services/api` | Go API (Gin, pgx, PostgreSQL) |
| `apps/mobile` | Expo app (iOS, Android, web) |
| `docs/` | Architecture and agent docs |
| `docker-compose.yml` | Local stack: PostgreSQL + API (port 18080) |
| `.github/workflows/ci.yml` | API, mobile, end-to-end and Docker jobs |

## 2. Backend

```text
services/api/
├─ cmd/api/main.go          # composition root: config → db → migrations → router
├─ cmd/api/*_test.go        # HTTP integration tests (real PostgreSQL)
├─ cmd/seed/                # demo data (refused when APP_ENV=production)
└─ internal/
   ├─ platform/             # cross-cutting, domain-agnostic
   │  ├─ config/            # env parsing & validation
   │  ├─ db/                # pgxpool + tracked, embedded SQL migrations
   │  ├─ middleware/        # auth (JWT + session check), CORS, headers, body limit, logging
   │  ├─ httpx/             # error envelope, UUID/pagination parsing
   │  ├─ ratelimit/         # in-memory token buckets (per IP / per user)
   │  ├─ media/             # image sanitising, storage interface, signed URLs
   │  ├─ realtime/          # WebSocket hub, single-use tickets
   │  ├─ mailer/            # SMTP / log mailer
   │  ├─ logger/            # structured, redacted logs
   │  └─ handlers/          # /health
   └─ features/             # domain modules
      ├─ auth/              # accounts, sessions, recovery, deletion
      ├─ profiles/          # profile, preferences, interests, location, public cards
      ├─ photos/            # upload/replace/reorder/delete, signed media serving
      ├─ matching/          # discovery, ranking, swipes, matches, unmatch
      ├─ chat/              # match conversations: messages, read receipts
      ├─ safety/            # blocks, reports
      └─ notifications/     # in-app notifications
```

Each feature has `handler.go` (HTTP binding, status mapping), `service.go`
(business rules), `repository.go` (explicit SQL), `model.go` and `routes.go`.
Pure rules live next to them (`profiles/rules.go`, `matching/ranking.go`) and
are unit-tested.

### Cross-feature collaboration

Features never import each other's repositories. Dependencies are small
interfaces injected in `main.go`:

| Consumer | Interface | Provider |
|---|---|---|
| `matching` | `CardLoader` (batch public profiles) | `profiles.Service` |
| `matching` | `Notifier` | `notifications.Service` |
| `matching`, `chat`, `safety`, `notifications` | `realtime.Publisher` | `realtime.Hub` |
| `auth` | `AccountDataPurger` (photo files) | `photos.Service` |
| `auth` | `SessionTerminator` (close sockets) | `realtime.Hub` |
| `middleware.RequireUser` | `SessionValidator` | `auth.Service` |

### Key flows

- **Discovery**: one SQL query applies hard filters (mutual gender and age
  preferences, distance with a bounding-box prefilter, discoverable, has a
  photo, not swiped, no block either way) and returns a bounded pool; two
  batch queries add shared-interest counts and "liked you" flags; the
  `Ranker` orders the pool; cards are loaded in 3 batch queries.
- **Swipe**: transaction + `pg_advisory_xact_lock` on the unordered pair →
  insert swipe (`ON CONFLICT DO NOTHING` ⇒ 409 on repeat) → if like and
  reciprocal like exists: create conversation, participants and match
  (unique pair). After commit: notifications + realtime events.
- **Chat access**: every chat endpoint goes through one SQL gate: caller is a
  participant, the conversation backs an active match, no block. Otherwise
  404 (existence is not revealed).
- **Unmatch / block**: delete the conversation; the match, participants and
  messages cascade. Swipes stay so profiles do not resurface.
- **Account deletion**: password check → collect photo keys → `DELETE FROM
  users` (cascades) → delete files → close sockets. Reports are kept with the
  user reference nulled.

### Security model

- JWT HS256 only (`WithValidMethods`, mandatory `exp`), 15 min access tokens,
  checked against the `sessions` row on every request (instant revocation).
- Refresh tokens: random 256-bit, stored as SHA-256, rotated on use.
- bcrypt passwords; constant-time-ish login for unknown e-mails.
- Rate limits: auth 10/min/IP, token refresh 60/min/IP, swipes 120/min/user, messages 60/min/user,
  uploads 30/10 min/user, reports 10/h/user. `TRUSTED_PROXIES` controls which
  `X-Forwarded-For` is honoured.
- Body limits: 64 KiB JSON, 12 MiB multipart.
- Uploads: content sniffing, dimension/pixel caps, EXIF orientation, JPEG
  re-encode (metadata stripped), random keys, path-traversal-safe storage,
  HMAC-signed expiring URLs with `nosniff` and a restrictive CSP.
- Location: rounded to 2 decimals before storage, never returned; distances
  are blurred.

## 3. Mobile app

```text
apps/mobile/src/
├─ api/          # the only place doing network I/O (client.ts + domain modules)
├─ state/        # AuthProvider, RealtimeProvider, shared queries
├─ navigation/   # RootNavigator (auth stack | onboarding | tabs + stack)
├─ features/     # screens and feature components
├─ ui/           # themed design-system components
├─ theme/        # light/dark palettes and tokens
└─ lib/          # pure, unit-tested helpers
```

- `api/client.ts` attaches the access token, refreshes it once on 401 with a
  single-flight lock, and normalises errors (`ApiError`, `NetworkError`).
- Sessions are stored in SecureStore (memory-only on web).
- TanStack Query caches server state; the realtime provider patches caches on
  WebSocket events and falls back to polling while disconnected.
- Navigation: signed-out stack → onboarding (until profile + photo + location
  step done) → tabs (Découvrir, Matchs, Activité, Profil) with Chat, profile
  detail, edit, settings and blocked list on the root stack.

## 4. Database

Migrations are plain SQL files embedded in the binary and applied once each
(`schema_migrations`). Older migration files from the boilerplate era are kept
for continuity with existing databases; modules that were removed (posts,
comments, votes, files, subscriptions) no longer have migrations, so new
databases never create those tables.

## 5. Testing strategy

| Level | Where |
|---|---|
| Unit (Go) | rules, ranking, media, signer, rate limiter, tickets, config, httpx |
| Service integration (Go) | `features/auth/integration_test.go` |
| HTTP integration (Go) | `cmd/api/main_integration_test.go` — full journeys, permissions, races, realtime |
| Unit/component (TS) | `apps/mobile/src/**/__tests__` (Jest, Testing Library) |
| API smoke | `apps/mobile/scripts/e2e-smoke.js` |
| UI end-to-end | `apps/mobile/e2e/web-journey.js` (Playwright on the web build) |
