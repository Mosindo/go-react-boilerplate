# Lueur architecture

This document explains how the repository is organised so developers and AI agents can navigate it and extend it without breaking its boundaries.

## 1. Monorepo layout

- `apps/mobile`: Expo / React Native client (iOS, Android, web).
- `services/api`: Go API (single Gin server, single shared `pgxpool`).
- `docker-compose.yml`: local stack (PostgreSQL + API + uploads volume).
- `.github/workflows/ci.yml`: API, mobile, end-to-end and Docker jobs.

## 2. Backend

```text
services/api/
├─ cmd/api/main.go          config → db pool → migrations → storage → router → http.Server (graceful shutdown)
├─ cmd/api/router.go        composition root: builds every feature and wires dependencies explicitly
├─ cmd/api/integration_test.go
├─ cmd/seed/                demo data generator (refused in production)
└─ internal/
   ├─ platform/
   │  ├─ config/            environment parsing and validation
   │  ├─ db/                pool, embedded migrations (tracked in schema_migrations, advisory lock)
   │  ├─ middleware/        JWT + session check, CORS, security headers, request id, logging, metrics
   │  ├─ httpx/             error format {"error","code"}, binding, UUID params, pagination limits
   │  ├─ ratelimit/         in-memory token bucket (per IP / per user)
   │  ├─ realtime/          WebSocket hub, single-use tickets, Publisher interface
   │  ├─ storage/           Store interface, local disk implementation, HMAC-signed media URLs
   │  ├─ mailer/            SMTP or development log mailer
   │  ├─ logger/            structured logs with secret redaction
   │  └─ handlers/          /health
   └─ features/
      ├─ auth/              register, login, refresh rotation, logout, password reset/change, account deletion
      ├─ profiles/          profile, preferences, privacy, interests, viewer-visible profiles (bulk hydration)
      ├─ photos/            upload/replace/delete/reorder, image sanitisation, signed media serving
      ├─ discovery/         candidate filtering (SQL) + Ranker interface (HeuristicRanker)
      ├─ matches/           swipes, race-free matching, unmatch
      ├─ chat/              conversations, messages, read state, local deletion
      ├─ moderation/        blocks and reports
      ├─ notifications/     persisted notifications + realtime push
      └─ realtime/          ticket and WebSocket endpoints
```

Every feature contains `handler.go`, `service.go`, `repository.go`, `model.go`, `routes.go`:

- **handler**: parse/validate transport input, call the service, write the response. No SQL, no business rules.
- **service**: business rules, authorization decisions, orchestration (notifications, realtime events). Returns `*httpx.APIError` for client errors.
- **repository**: SQL only (pgx, no ORM). Multi-step writes use transactions.

Cross-feature dependencies go through small interfaces declared by the consumer (`matches.Notifier`, `chat.ProfileSummaries`, `auth.MediaCleaner`, …), wired in `router.go`. A few transaction helpers are shared intentionally (`matches.LockPair`, `matches.DeleteMatchBetween`, used by moderation) so that blocking and unmatching follow exactly the same rules.

### Key flows

- **Swipe**: transaction → `pg_advisory_xact_lock(pair)` → validate actor/target (complete profile, discoverable, not blocked) → insert swipe (`ON CONFLICT DO NOTHING` = no duplicates) → if like and reciprocal like exists → create match + conversation + participants. After commit: realtime `match.new` + notifications for both.
- **Discovery**: SQL applies hard filters (mutual gender and age preferences, both members' max distance with bounding box + haversine, has photo, discoverable, not moderated, never swiped by viewer, no block either way) and returns a bounded pool; `Ranker.Rank` orders it; `profiles.Service.Hydrate` loads cards in 3 queries regardless of page size.
- **Chat authorization**: every chat operation starts with `Membership(user, conversation)`; conversations only exist while their match exists (`ON DELETE CASCADE`).
- **Media**: uploads are sniffed, dimension-checked, decoded, downscaled and re-encoded to JPEG (no metadata), stored under a random key; the API only returns signed, expiring `/media/<key>` URLs to viewers allowed to see the profile.

### Database

See `internal/platform/db/migrations/`. Highlights: normalized-email unique index, `CHECK` constraints for every enumerated or bounded field, `swipes (actor_id, target_id)` primary key, `matches (user_low_id < user_high_id)` unique pair, partial indexes for discovery and unread notifications, `messages (conversation_id, created_at DESC)`.

## 3. Mobile

```text
apps/mobile/
├─ App.tsx                  SafeArea → Theme → QueryClient → Auth → RootNavigator + ToastHost
└─ src/
   ├─ api/                  client.ts (fetch, timeouts, error codes, single-flight token refresh), endpoints.ts, types.ts
   ├─ hooks/                useAuth (session state machine), queries (React Query keys/hooks), useRealtime (WebSocket → cache),
   │                        usePhotoPicker, useSafety (block/report flows)
   ├─ navigation/           RootNavigator: auth stack | onboarding | app stack (tabs + modals), typed params
   ├─ features/             screens grouped by domain (auth, onboarding, discover, profile, chat, notifications, settings, safety)
   ├─ ui/                   design-system primitives (theme-aware, accessible)
   ├─ theme/                palettes (light/dark), type scale, spacing, radii
   ├─ lib/                  pure helpers (format, validation, labels, event bus)
   └─ store/                token storage (SecureStore on native, memory on web)
```

Rules:

- UI code never calls `fetch`: it uses `src/api/endpoints.ts` through hooks.
- Server state lives in React Query; realtime events update or invalidate the cache; when the socket is down, lists poll.
- Business rules are enforced by the API; client validation only gives instant feedback.

## 4. Testing strategy

- Go unit tests for pure logic (validation, image processing, ranking, rate limiting, signatures, tickets).
- Go integration tests (`cmd/api/integration_test.go`) drive the real router against PostgreSQL (`DATABASE_URL_TEST`, truncated on each test).
- Mobile unit tests (`apps/mobile/test`) for pure helpers.
- `scripts/e2e-smoke.js`: API journey against a running stack.
- `e2e/web-critical-flow.js`: Playwright drives the web build through the full user journey, with a counterpart controlled through the API.
