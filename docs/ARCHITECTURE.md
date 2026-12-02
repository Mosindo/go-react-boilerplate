# Lueur — Architecture

## Overview

```
┌──────────────────────────┐   HTTPS (REST, JSON)        ┌──────────────────────────────┐
│ Expo app (iOS/Android/web)│ ─────────────────────────▶ │ Go API (Gin, single server)   │
│  React Query caches       │ ◀── WebSocket events ────── │  features → services → repos  │
└──────────────────────────┘   (/realtime/ws?ticket=…)    │  realtime hub (in-process)    │
                                                          └──────┬───────────────┬───────┘
                                                                 │ pgxpool       │ files
                                                          ┌──────▼─────┐  ┌──────▼──────┐
                                                          │ PostgreSQL │  │ UPLOAD_DIR  │
                                                          └────────────┘  └─────────────┘
```

## Backend

Layering inside every feature: `routes.go` (paths + middleware) → `handler.go` (bind input, call service, map errors via `httpx.Fail`) → `service.go` (business rules, validation, realtime publishing) → `repository.go` (SQL, transactions). Business errors are `apperr.Error` values carrying status + machine code + French message; anything else becomes a logged 500.

Error envelope: `{"error": "<message for humans>", "code": "<machine_code>"}`.

Pagination: keyset cursors (`?cursor=` opaque base64 of `(created_at, id)`, `?limit=` bounded per endpoint) on messages, conversations, notifications and received likes. Discovery returns a bounded batch (default 10, max 30) and never needs a cursor because answered profiles are excluded.

### Endpoints

| Method & path | Auth | Description |
| --- | --- | --- |
| `GET /health` | – | DB ping |
| `POST /auth/register` · `/auth/login` | – (rate-limited) | Returns `accessToken` (15 min), `refreshToken` (30 days, rotated), `user` |
| `POST /auth/refresh` · `/auth/logout` | – | Rotate / revoke the refresh token |
| `POST /auth/password/forgot` · `/auth/password/reset` | – (rate-limited) | E-mailed 8-char code, 30 min, 5 attempts, revokes all sessions |
| `GET /me` · `DELETE /me` · `POST /me/password` | ✓ | Account, deletion (password required), password change (revokes other sessions) |
| `GET /interests` | ✓ | Interest catalogue |
| `GET/PUT /me/profile` · `PUT /me/preferences` · `PATCH /me/privacy` | ✓ | Own profile, discovery preferences, visibility / distance display |
| `PUT/DELETE /me/location` | ✓ | Approximate location (rounded to 0.01°) |
| `GET /profiles/:userId` | ✓ | Public profile (404 if blocked either way or hidden and not matched) |
| `GET /me/photos` · `POST /me/photos` · `PUT /me/photos/order` · `PUT/DELETE /me/photos/:id` | ✓ | Photo management (multipart field `photo`, max 6) |
| `GET /media/photos/:id?exp&sig` | signature | Photo bytes (signed, expiring URL) |
| `GET /discovery` | ✓ | Ranked batch of eligible profiles |
| `POST /swipes` | ✓ | `{targetUserId, action: like|pass}` → `{matched, match?, profile?}` |
| `GET /likes/received` | ✓ | Members who liked you and await an answer |
| `DELETE /matches/:id` | ✓ | Unmatch (closes the conversation for both) |
| `GET /conversations` · `GET/DELETE /conversations/:id` | ✓ | Inbox, single conversation, local delete |
| `GET/POST /conversations/:id/messages` · `POST /conversations/:id/read` | ✓ | Messages (cursor), send, read receipt |
| `GET/POST /blocks` · `DELETE /blocks/:userId` · `POST /reports` | ✓ | Safety |
| `GET /notifications` · `POST /notifications/:id/read` · `POST /notifications/read-all` · `GET /me/badges` | ✓ | Notification centre and counters |
| `POST /realtime/ticket` · `GET /realtime/ws?ticket=` | ✓ / ticket | WebSocket |

### Realtime events

`ready`, `message.created` (to both participants), `conversation.read` (to the peer), `match.created` and `notification.created` (to both members), `match.ended` (to both, on unmatch/block/report). The client treats events as cache hints and refetches on reconnect, so a lost event never corrupts state.

### Data model

```
users 1─1 profiles, 1─1 preferences, 1─n photos, n─n interests (user_interests), 1─n sessions
users ─< swipes >─ users            PK (from_user_id, to_user_id), action like|pass
users ─< matches >─ users           ordered pair (user_a_id < user_b_id) UNIQUE, ended_at
matches 1─1 conversations 1─n messages; conversation_participants (last_read_at, hidden_at)
users ─< blocks >─ users            PK (blocker, blocked)
reports (reporter/reported SET NULL on deletion), notifications (per user)
```

### Matching algorithm

1. **Eligibility (SQL)**: visible profile with ≥ 1 photo, candidate's gender ∈ my preferences and mine ∈ theirs, both ages within the other's range, distance ≤ min(both max distances) when both shared a location, not already swiped by me, no block either way, demo profiles excluded in production. At most 100 candidates, most recently active first.
2. **Ranking (Go, `discovery.Ranker`)**: `3·activity + 2·proximity + 1.5·shared interests + 1·already likes me`. Swap the ranker to experiment without touching the rules.
3. **Swipe (transaction)**: pair advisory lock → validate both sides → insert swipe (`ON CONFLICT DO NOTHING` ⇒ 409 if repeated) → if like and reciprocal like exists → insert match (unique pair), conversation, participants, notifications. A pair can match at most once; ended matches are never silently recreated.

### Security summary

JWT HS256 only (method + alg checked, `exp` and `iat` required) plus a session check (revoked sessions rejected within 15 s; sockets closed on password change/reset), bcrypt passwords (8–72 bytes, letter + digit), constant-time login for unknown e-mails, hashed refresh tokens and reset codes, refresh rotation guarded by the current hash, security headers + HSTS on HTTPS, strict CORS allow-list, configurable trusted proxies, rate limits (credentials, swipes, messages, uploads, reports, location/preference changes, discovery, realtime tickets), bounded concurrent image decoding, pair-level advisory locks shared by swipe/unmatch/block, coarse distances (under 5 km, then 5/10 km steps), request size limits, server-side validation of every input, authorization in SQL predicates, uploads validated by content and re-encoded, signed media URLs, approximate location only, logs redact tokens/passwords.

## Frontend

- `api/client.ts` is the single network entry point: adds the bearer token, maps errors to `ApiError(status, code, message)`, refreshes the session once on `invalid_token` (single-flight) and retries.
- `state/AuthProvider` restores the session (`expo-secure-store` on native, memory on web), exposes `signIn/signOut/reloadUser`, and signs out automatically when tokens are cleared.
- Navigation is state-driven: signed out → auth stack; signed in but `onboardingComplete=false` → onboarding; otherwise tabs + stack screens/modals.
- Server state lives in React Query (`state/queries.ts`, keys in `state/queryClient.ts`); `RealtimeProvider` updates those caches from WebSocket events.
- Design system in `ui/` + `theme/` (light/dark palettes, spacing, radii); screens never hard-code colors.
