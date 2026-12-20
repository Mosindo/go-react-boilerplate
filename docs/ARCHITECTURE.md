# Meetsme – Architecture

Meetsme is a free dating app: a Go API (`services/api`), a PostgreSQL database and an Expo / React Native
client (`apps/mobile`, also exported to the web). This document explains how the pieces fit together and the
decisions behind them. The HTTP contract lives in [API.md](API.md).

## 1. Repository layout

```text
.
├─ apps/mobile/            Expo app (iOS, Android, web)
├─ services/api/           Go API
│  ├─ cmd/api/             composition root (config, DB, storage, HTTP server)
│  ├─ cmd/seed/            demo data (refuses to run in production)
│  └─ internal/
│     ├─ app/              router assembly + HTTP integration tests
│     ├─ features/         auth, profiles, photos, discovery, chat, safety, notifications
│     └─ platform/         config, db + migrations, httpx, middleware, authtoken, ratelimit,
│                          storage, media (signed URLs), imageproc, realtime, mailer, logger
├─ docs/                   API contract and architecture
└─ docker-compose.yml      Postgres + API
```

## 2. Backend

Each feature has the same shape: `model.go` (types), `repository.go` (SQL only), `service.go` (business
rules), `handler.go` (HTTP binding and error mapping), `routes.go`. Handlers never contain SQL; services never
touch Gin. Shared conventions (error envelope `{error, code, fields}`, strict JSON binding with unknown fields
rejected, UUID path params, keyset cursors, body limits) live in `platform/httpx`.

| Feature | Responsibility |
| --- | --- |
| `auth` | register, login, refresh rotation, logout, password reset codes, change password, account deletion |
| `profiles` | profile, preferences, interests, coarse location, visibility (pause) |
| `photos` | upload / replace / delete / reorder, signed media serving |
| `discovery` | feed, public profile, swipes, matching, likes received |
| `chat` | conversations, messages, read receipts, local hide, unmatch |
| `safety` | blocks, reports, automatic review threshold |
| `notifications` | in-app notifications, read state, navigation badges |

Cross-feature calls are one-directional and explicit: `discovery` uses `chat.Service.Summary` to build the
"match" payload, and features insert notifications through `notifications.Insert` inside their own
transaction so a notification never exists without the event it describes.

### Authentication

- Passwords: bcrypt (cost 12), policy 8–128 chars with a letter and a digit. Unknown emails still run a bcrypt
  comparison so login timing does not reveal accounts.
- Access tokens: HS256 JWT, 15 minutes, issuer/subject/expiry/session claims all required; any other algorithm
  is rejected (`platform/authtoken`).
- Refresh tokens: 256-bit random, stored as SHA-256 hashes, rotated on each use with a compare-and-swap so a
  token works exactly once. Password change revokes other sessions; password reset revokes all.
- Recovery: 6-digit code, HMAC-hashed, 15 min, 5 attempts, only the newest code is valid. Sent through SMTP
  (`SMTP_*`), or written to the log in development. Production refuses to start without SMTP.

### Matching

- `swipes` has one row per (swiper, target) — a person is never shown twice and repeated likes return 409.
- A like takes a transaction-scoped advisory lock on the user pair, records the swipe and checks the reverse
  like. Mutual likes create one `matches` row (`user_low_id < user_high_id`, unique), its `conversation`, both
  participants and two notifications atomically. A concurrency test fires both likes simultaneously.
- The feed applies hard filters in SQL — mutual gender preferences, mutual age ranges, mutual maximum
  distance (haversine with a bounding-box pre-filter), not swiped, not blocked either way, visible, not under
  review, at least one photo — then orders by `rankingExpr` (`discovery/ranking.go`): liked-you boost,
  recent activity, shared interests, distance penalty, stable daily shuffle. Changing the recommendation
  strategy means changing that one expression or replacing `Repository.Feed`.
- "Who liked me" is free (`/likes/received`): there is no paywall anywhere.

### Chat & realtime

- Conversations exist only for matches. Every read/write checks membership in `conversation_participants`;
  the insert itself repeats the check so a concurrent unmatch/block cannot let a message through. Outsiders
  get 404 (no existence leak).
- Read receipts use `last_read_at`; local deletion sets `hidden_at` (history before it stays hidden for that
  user, the conversation comes back on a new message). Unmatch and block delete the match, cascading to the
  conversation and messages.
- `GET /ws` is a WebSocket hub (`platform/realtime`). The client authenticates with a token message (no token
  in the URL, no cookies), then receives `message.created`, `conversation.read`, `conversation.removed`,
  `match.created`, `notification.created`. The hub is in-memory: with several API replicas, plug a
  Postgres LISTEN/NOTIFY or broker fan-out behind the `realtime.Publisher` interface.

### Photos & privacy

- Uploads are sniffed from bytes (JPEG/PNG only), bounded to 8 MB and 40 MP *before* decoding, decoded,
  downscaled to 1600 px and re-encoded as JPEG — which drops EXIF metadata such as GPS. Max 6 photos,
  contiguous positions (0 = main photo), per-user advisory lock for mutations.
- Files are stored under random keys behind a `storage.Store` interface (local disk today; S3-compatible
  storage can be added without touching features). They are served only through HMAC-signed URLs that
  expire (6–12 h window, stable for caching), handed out exclusively by endpoints that authorised the viewer.
- Location is rounded to two decimals (~1 km) before storage, never returned, and other users only see a
  distance rounded to the kilometre (minimum 1 km). Users can remove their location or pause their profile.

### Safety

- Block: hides both people from each other everywhere and removes any match/conversation.
- Report: stored for moderation (kept even if accounts are deleted), automatically blocks, and a profile with
  3 distinct open reports is flagged `under_review` and leaves discovery.
- Account deletion: password confirmation, deletes the user (FK cascades: profile, preferences, photos,
  interests, swipes, matches, conversations, messages, blocks, notifications, sessions), removes photo files,
  and notifies former matches in realtime.
- Rate limits (in-memory fixed windows): credentials per IP, swipes/messages/uploads/reports per user.
  `TRUSTED_PROXIES` controls which `X-Forwarded-For` values are believed.

## 3. Database

Schema: `internal/platform/db/migrations/001_init.sql`. Migrations are embedded, applied once each in order,
tracked in `schema_migrations`, inside a transaction and under an advisory lock (safe with several replicas).
Add a new numbered file for every change; never edit an applied migration.

Tables: `users`, `sessions`, `password_reset_codes`, `profiles`, `preferences`, `photos`, `interests`
(reference data seeded by the migration), `user_interests`, `swipes`, `matches`, `conversations`,
`conversation_participants`, `messages`, `blocks`, `reports`, `notifications`.

All relations use foreign keys with explicit `ON DELETE` behaviour; enums, lengths, age range, coordinates
and self-references are guarded by `CHECK` constraints; uniqueness protects emails, swipes, match pairs,
photo positions (deferrable for reordering) and open report pairs. Hot paths are indexed (likes received,
conversation messages by time, notifications by user/time, unread notifications, discoverable profiles,
locations). List queries are keyset-paginated and load photos/interests for a whole page in two queries.

## 4. Frontend

`apps/mobile` is an Expo SDK 54 app written in strict TypeScript.

- `src/api/` is the only place that talks to the network: a typed client (base URL resolution, timeouts,
  error envelope parsing, single-flight token refresh on 401) plus one module per API area and the realtime
  WebSocket client that updates the React Query cache.
- React Query owns server state (paginated lists use infinite queries); session tokens live in
  `expo-secure-store`.
- Screens are grouped by flow (auth, onboarding, discover, likes, chats, profile/settings) and built from
  shared UI primitives with light/dark themes.

See the "Frontend" section of the root README for screens and scripts.

## 5. Testing strategy

- Go unit tests: validation rules, age/birthdate maths, location coarsening, password policy, JWT rejection
  cases (alg none, HS512, missing exp…), signed URLs, image processing, rate limiter, feed query building.
- Go integration tests (`internal/app`, real PostgreSQL, real router): auth & recovery, profile & photos,
  discovery filters, like → match → chat → read → hide → unmatch, concurrent mutual likes, block & report,
  account deletion, WebSocket events, rate limiting.
- End to end: `apps/mobile` scripts exercise the full API scenario and the critical UI flow in a browser
  (Playwright on the web export).
