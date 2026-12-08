# Lueur architecture

This document explains how the code is organized and why, so that contributors (humans and agents) can extend it without breaking its guarantees.

## 1. Overview

```text
 Expo app (iOS / Android / web)
   │  REST (JSON, Bearer access token)          WebSocket (/realtime?ticket=…)
   ▼                                              ▼
 Go API (Gin) ── features: auth · profiles · photos · discovery · chat · safety · notifications · realtime
   │                     │
   ▼                     ▼
 PostgreSQL         Storage (local disk, signed URLs)
```

One HTTP server, one shared `pgxpool`, no ORM. Migrations are embedded and applied at boot.

## 2. Backend layout

```text
services/api/
├─ cmd/api/main.go          config, DB, migrations, storage, HTTP server with timeouts + graceful shutdown
├─ cmd/api/router.go        composition root: middleware chain, rate limits, feature wiring
├─ cmd/seed/                demo data (create / purge)
└─ internal/
   ├─ platform/
   │  ├─ config/            env parsing + validation (rejects weak JWT secrets)
   │  ├─ db/                pool, retry, tracked migrations (advisory lock)
   │  ├─ middleware/        RequireUser (JWT + session check), CORS, security headers, body limit,
   │  │                     token-bucket rate limiter, request id/log/metrics
   │  ├─ errors/            typed application errors carrying HTTP status + code
   │  ├─ httpx/             handler helpers: Fail, BindJSON, UUIDParam, QueryLimit
   │  ├─ geo/               coordinate snapping, haversine, distance display rounding
   │  ├─ storage/           Storage interface, local implementation (path-safe), HMAC URL signer
   │  ├─ mailer/            SMTP or development log mailer
   │  ├─ realtime/          in-memory hub (per-user fan-out) + one-time tickets
   │  └─ logger/            structured logs with secret redaction
   └─ features/<name>/      model.go · repository.go (SQL) · service.go (rules) · handler.go (HTTP) · routes.go
```

Rules:
- Handlers never contain SQL or business rules; services never touch `gin`; repositories never decide HTTP statuses.
- Cross-feature dependencies go through small interfaces declared by the consumer (e.g. `discovery.ProfileReader`, `chat.Notifier`, `auth.AccountCleaner`) and are wired in `router.go`.
- Services return `*apperrors.Error` for expected failures; `httpx.Fail` renders `{error, code}` with the right status, anything else becomes an opaque 500 (details only in logs).

## 3. Data model

| Table | Key points |
| --- | --- |
| `users` | normalized unique e-mail, bcrypt hash, `last_active_at` (updated at most every 5 min by the auth middleware) |
| `sessions` | hashed refresh tokens, rotation on refresh (conditional on the presented hash), revocation |
| `password_resets` | HMAC of a 6-digit code, 15 min TTL, 5 attempts, single use, 1 min cooldown |
| `profiles` | 1:1 with users; name, birthdate, gender, bio, job, height, goal, city, `approx_lat/lng` (grid-snapped), `is_visible`, `show_distance` |
| `preferences` | 1:1; `interested_in` (subset of genders), age range 18–99, max distance 1–500 km |
| `interests`, `user_interests` | catalog + many-to-many (max 10 per user, enforced in the service) |
| `photos` | max 6 per user, `UNIQUE (user_id, position) DEFERRABLE` for atomic reordering, random storage keys |
| `swipes` | PK `(swiper_id, target_id)`: one decision per pair, `like` or `pass` |
| `matches` | ordered pair `user_low_id < user_high_id` + unique: no duplicate or mirrored match; `ended_at` for unmatch/block; `last_message_at` |
| `match_members` | per-user `last_read_at` (read receipts, unread counts) |
| `messages` | 1–2000 chars, indexed `(match_id, created_at DESC, id DESC)` for cursor pagination |
| `blocks` | PK pair, indexed both directions |
| `reports` | reason enum, details, status; one open report per pair; user refs `ON DELETE SET NULL` |
| `notifications` | `match` / `message`; partial unique index groups unread notifications by `(user, type, ref)` |

Every user-owned row references `users(id) ON DELETE CASCADE`, which makes account deletion complete by construction.

## 4. Matching

1. **Candidates** (`discovery/ranking.go`, one SQL query): hard filters are mutual — each side's gender must be in the other's `interested_in`, each side's age in the other's range, distance within the smaller of both maxima (when both shared a location), profile complete and visible, not already swiped, no block in either direction. Results are ordered by a documented additive score (liked-you boost, shared interests, recency, distance penalty, stable daily jitter) and hydrated with photos/interests in batched queries (no N+1).
2. **Swipe** (`discovery/repository.go`): inside a transaction holding `pg_advisory_xact_lock(pair)`, the target is re-validated (complete, visible, not blocked), the swipe is inserted (`ON CONFLICT DO NOTHING` → 409 if repeated), and for a like the reverse like is checked; if present the match and its two members are created. Both users receive a `match.new` event and a notification.
3. **Unmatch / block** set `ended_at`: the conversation disappears for both and every chat endpoint answers 404 (same answer as for a stranger, so match ids cannot be probed).

## 5. Realtime

- `POST /realtime/ticket` (authenticated) returns a random single-use ticket valid 30 s; `GET /realtime?ticket=` upgrades to a WebSocket. JWTs never appear in URLs or access logs.
- The hub keeps per-user connection sets; slow consumers are dropped (the client reconnects with exponential backoff and refetches).
- Events are hints: the client patches or invalidates React Query caches. REST remains the source of truth, so a missed event is healed on the next fetch; without a socket the chat polls every 10 s.
- Scaling out: replace the in-memory hub behind `realtime.Publisher` with Redis pub/sub or Postgres `LISTEN/NOTIFY`.

## 6. Security model

- **Authentication**: HS256 access tokens (15 min, `exp` required, algorithm pinned) + opaque refresh tokens (30 days, stored hashed, rotated). The middleware also verifies that the session is still active, so logout, password changes and deletion are immediate.
- **Authorization**: every query is scoped to the caller (`WHERE user_id = $caller`, membership joins for chat). Non-members get 404.
- **Input validation**: JSON binding + service-level normalization (trim, control-character stripping, rune-based limits, enums, UUID path params, bounded pagination). Body size limited to 1 MiB (uploads 10 MiB).
- **Uploads**: type sniffed from content (JPEG/PNG/WebP only), dimensions checked before decoding (decompression bombs), EXIF orientation applied, image re-encoded to JPEG (metadata stripped, polyglots neutralized), random storage keys, path traversal-safe storage, files served only through expiring HMAC signatures with `Cache-Control: private`.
- **Abuse**: token-bucket rate limits — global per IP, credentials per IP, swipes/messages/uploads/reports per user; 429 with `Retry-After`.
- **Enumeration**: login has equalized timing for unknown e-mails; password recovery always answers 202.
- **Privacy**: coarse location only (~1 km grid), rounded distances, optional distance hiding, profile pausing, blocks hide both sides, reporting auto-blocks.
- **Secrets**: only from the environment; weak/placeholder `JWT_SECRET` refused; logs redact tokens and passwords.

## 7. Frontend

```text
App.tsx → SafeAreaProvider → ThemeProvider (light/dark) → QueryClientProvider → AuthProvider → RootNavigator
RootNavigator
├─ signed out: Welcome · SignIn · SignUp · ForgotPassword
└─ signed in: (profile incomplete at first load) Onboarding (5 steps)
              otherwise RealtimeProvider + stack:
                 Tabs (Discover · Matches · Activity · Profile)
                 Chat · ProfileDetail · EditProfile · EditPhotos · Preferences · Privacy · Account
                 + MatchModal overlay
```

- UI code never calls `fetch`: screens use `src/api/*` modules and React Query hooks (`src/api/hooks.ts`).
- `api()` attaches the access token, refreshes it once on 401 (single-flight) and signs out on a definitive 401.
- Tokens live in the OS keychain (expo-secure-store); on web, in `sessionStorage`.
- Lists use `FlatList` with cursor pagination; images use `expo-image` with memory+disk cache and signed URLs that stay stable for an hour (cache friendly).
- Photos are cropped (4:5) and compressed on the device before upload.
- Styling: tokens in `src/theme/tokens.ts`, primitives in `src/ui`. Accessibility: roles, labels, live regions on errors, 44px+ touch targets, font scaling capped at 1.6×.

## 8. Adding a feature

1. Add a migration `services/api/internal/platform/db/migrations/00N_<name>.sql`.
2. Create `internal/features/<name>/` with model, repository, service, handler, routes; declare the interfaces you need from other features.
3. Wire it in `cmd/api/router.go`.
4. Add unit tests next to the service and an integration test in `cmd/api/integration_test.go`.
5. Add the client module in `apps/mobile/src/api`, hooks in `hooks.ts`, screens in `src/screens`.
6. Run `scripts/qa.sh`.
