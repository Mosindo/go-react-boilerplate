# Lueur architecture

Lueur is a free dating app: an Expo client (`apps/mobile`) talking to a Go API (`services/api`) backed by PostgreSQL. This document describes the boundaries, the data model and the main flows so contributors can extend the product safely.

## Backend (`services/api`)

```text
cmd/api/              composition root (newRouter) + HTTP integration tests
cmd/seed/             demo data generator (refuses APP_ENV=production)
internal/platform/
  authn/              HS256 access tokens bound to a session; session revocation check
  config/             environment loading and validation
  db/                 pgx pool, embedded migrations, schema_migrations tracking
  httpx/              typed errors ({error, code}), binding, UUID/query parsing
  logger/             structured logs with secret redaction
  mailer/             SMTP / dev log / disabled mailers
  media/              HMAC-signed, expiring photo URLs
  middleware/         security headers, CORS, request id, logs, auth, rate limit, body limit
  realtime/           in-memory hub + WebSocket gateway
  storage/            Storage interface + local disk implementation
internal/features/
  auth/               register, login, refresh rotation, logout, recovery, password change, account deletion
  profiles/           profile, preferences, interests, location, public profile cards, domain rules
  photos/             upload pipeline, ordering, replacement, deletion, signed media serving
  discovery/          candidate selection (SQL) + pluggable Ranker (Go)
  matching/           swipes, race-free match creation, unmatch
  chat/               match-scoped conversations, messages, read receipts
  safety/             blocks and reports (evidence capture + auto-block)
  notifications/      in-app notifications + realtime push
```

Rules:

- Each feature is `handler.go` (HTTP only) → `service.go` (business rules) → `repository.go` (SQL only), plus `model.go` and `routes.go`.
- Services return `*httpx.Error` for expected failures; handlers call `httpx.Fail`, which renders them or logs unknown errors as a generic 500.
- Cross-feature needs go through small interfaces declared by the consumer: `ProfileCards` (public profile rendering), `notifications.Notifier`, `realtime.Publisher`, `chat.Presence`, `auth.SessionTerminator`.
- One `pgxpool` shared by all repositories, one Gin engine served by one `http.Server` with graceful shutdown.

## Data model

| Table | Purpose | Key constraints |
| --- | --- | --- |
| `users` | account, `is_demo`, `last_active_at` | unique normalized email |
| `sessions` | refresh-token sessions (hash only) | unique token hash; access tokens carry the session id |
| `password_resets` | hashed 6-digit codes, attempts, expiry | latest code only, 5 attempts, 30 min |
| `profiles` | public profile + coarse coordinates | 18+ enforced by the service, location pair check |
| `preferences` | interested in, age range, distance, privacy toggles | genders subset, 18 ≤ min ≤ max ≤ 99, 1–500 km |
| `interests`, `user_interests` | reference catalogue + selections | max 10 per member (service) |
| `photos` | storage key, position, size | position 0–5, unique (user, position) deferrable, unique key |
| `swipes` | like/pass decisions | PK (swiper, target), no self-swipe |
| `matches` | one row per pair | `user_a_id < user_b_id`, unique pair |
| `messages` | match-scoped messages, `read_at` | FK cascade from matches, 1–2000 chars |
| `blocks` | bidirectional hiding | PK (blocker, blocked) |
| `reports` | moderation queue with JSON evidence | FKs `SET NULL` to keep history |
| `notifications` | in-app notifications | indexed by (user, created_at) and unread |

Deleting a user cascades to every personal row; the service also deletes the photo files.

## Key flows

**Authentication.** Login issues an access token (15 min, HS256, `uid` + `sid` + `exp` required) and an opaque refresh token stored hashed. Every authenticated request verifies the token and that its session is still active, so logout, password reset and account deletion revoke access immediately. The client refreshes once (single-flight) on a 401 and retries.

**Discovery.** `discovery.Repository.Candidates` returns up to 200 eligible profiles: both members' gender preferences, both age ranges, both maximum distances (bounding box on the geo index, then haversine), discoverable, has a photo, not already swiped, no block in either direction, demo profiles hidden in production, client-provided `exclude` list. `discovery.Ranker` orders them; the top N are rendered as public cards in three batched queries (profiles, photos, interests).

**Matching.** `POST /swipes` inserts the decision inside a transaction holding an advisory lock on the canonical pair. A like answered by an existing like creates the match (`ON CONFLICT DO NOTHING`). Both members receive a `match.created`/notification.

**Chat.** Every conversation operation first checks membership of the match (`Membership`), which is the single authorization gate. Messages are paginated with a keyset cursor. Read receipts are hidden from the sender when the reader disabled them.

**Realtime.** Clients open `GET /ws` and authenticate with their access token in the first frame. The hub fans out events per user; slow consumers are disconnected rather than blocking publishers; clients resync over REST after reconnecting. Horizontal scaling requires replacing the in-memory hub (and the in-memory rate limiter) with shared infrastructure.

**Photos.** Upload → size cap → content sniffing (JPEG/PNG/WebP) → dimension/pixel-count checks → decode → resize (≤ 1600 px) → JPEG re-encode (drops metadata) → random key → storage → DB row. Media is served only through HMAC-signed URLs that expire within two hours and only while the photo row exists.

## Frontend (`apps/mobile`)

- `src/api`: the only place that performs network calls (`apiRequest`), with token refresh, timeouts and French error messages keyed by API error codes.
- `src/hooks`: `useAuth` (session state machine) and React Query hooks (`useMyProfile`, `useConversations`, `useMessages`, `useNotifications`…).
- `src/realtime`: WebSocket client (auth handshake, heartbeat, backoff, foreground awareness) and `RealtimeBridge`, which updates React Query caches from events.
- `src/navigation`: auth stack → onboarding (until profile, photo and location exist) → app stack with tabs (Découvrir, Messages, Activité, Profil).
- `src/features`: domain components (profile form, photo manager, swipe card, match modal, location sharing).
- `src/shared`: design tokens and primitives, layout, feedback (banner, toasts), formatting.

## Testing

- Go unit tests for rules (age, distance rounding, validation, ranking, image pipeline, JWT, rate limiting, storage, signed URLs).
- Go HTTP integration tests against PostgreSQL (`DATABASE_URL_TEST`).
- Node unit tests for client-side rules (`npm test`).
- `npm run e2e:smoke` (API) and `npm run e2e:ui` (Playwright on the web build) for the critical path.
