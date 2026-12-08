# Lueur

**Lueur** is a free, open dating app: create a profile, discover people nearby, like or pass, match when the interest is mutual, and chat in real time.

It is 100 % free for its users. There are no subscriptions, no paywall, no paid boosts, no artificial like limits and no ads. Every feature is available to everyone.

| Area | What users can do |
| --- | --- |
| Account | Sign up, sign in, recover a forgotten password with an e-mailed code, change password, sign out, delete the account and all its data |
| Profile | First name, age (from birthdate, 18+ only), gender, up to 6 photos, bio, job, city, height, what they are looking for, up to 10 interests |
| Discovery | Swipe deck (or buttons) with photo browsing, full profile view, shared interests highlighted, approximate distance |
| Matching | Like / pass, mutual like = match, celebration screen, profiles never come back once handled (passes can be reset) |
| Chat | Conversation per match, realtime delivery over WebSocket, timestamps, read receipts ("Seen"), unread counters, unmatch |
| Notifications | In-app activity feed for matches and messages, realtime badges, mark as read |
| Preferences | Who to see (women / men / non-binary people), age range, maximum distance |
| Privacy & safety | Pause visibility, hide distance, block, report (reporting also blocks), blocked-people list, coarse location only |

---

## Table of contents

1. [Tech stack](#tech-stack)
2. [Architecture](#architecture)
3. [Quick start (Docker)](#quick-start-docker)
4. [Local development](#local-development)
5. [Environment variables](#environment-variables)
6. [Database & migrations](#database--migrations)
7. [Demo data (seed)](#demo-data-seed)
8. [Tests & quality](#tests--quality)
9. [Building & deployment](#building--deployment)
10. [API reference](#api-reference)
11. [Key technical decisions](#key-technical-decisions)
12. [Known limits & next steps](#known-limits--next-steps)

---

## Tech stack

| Layer | Choice |
| --- | --- |
| Mobile / web client | React Native 0.81 + Expo SDK 54, TypeScript (strict), React Navigation 6, TanStack Query 5, expo-image, expo-image-picker / -manipulator, expo-location, expo-secure-store |
| API | Go 1.24, Gin, pgx (pool), explicit SQL (no ORM), JWT HS256 access tokens + rotating refresh tokens, bcrypt, gorilla/websocket, golang.org/x/image |
| Database | PostgreSQL 16 |
| Infra | Docker (multi-stage, non-root image), Docker Compose, GitHub Actions |
| Quality | `go vet`, `gofmt`, Go unit + integration tests (real Postgres), ESLint (expo config), Prettier, Jest, API smoke test, Playwright web E2E |

## Architecture

```text
.
├─ apps/mobile/                 Expo app (iOS, Android, web)
│  ├─ App.tsx                   providers: safe area, theme, React Query, auth
│  ├─ src/api/                  typed API client (auto refresh), domain modules, React Query hooks
│  ├─ src/auth/                 session provider + secure token storage
│  ├─ src/realtime/             WebSocket provider (ticket auth, reconnect, cache updates)
│  ├─ src/navigation/           auth stack / onboarding / tabs + stack
│  ├─ src/screens/              auth, onboarding, discover, matches (chat), activity, profile
│  ├─ src/components/           photo manager, swipe card, safety menu, match modal...
│  ├─ src/ui/                   design-system primitives (Text, Button, TextField, ActionSheet, Toast...)
│  ├─ src/theme/                light/dark tokens
│  ├─ src/lib/                  formatting, validation, device helpers
│  ├─ e2e/                      Playwright web E2E + shared helpers
│  └─ scripts/                  API smoke test, phone launcher
├─ services/api/                Go API
│  ├─ cmd/api/                  composition root (main.go, router.go) + integration tests
│  ├─ cmd/seed/                 demo data generator / purger
│  └─ internal/
│     ├─ platform/              config, db (+ migrations), middleware (auth, CORS, rate limit...),
│     │                         errors, httpx, logger, geo, storage (+ URL signer), mailer, realtime hub
│     └─ features/              auth, profiles, photos, discovery, chat, safety, notifications, realtime
├─ docker-compose.yml           Postgres + API
├─ scripts/qa.sh                full local quality gate
└─ docs/ARCHITECTURE.md         deeper design notes
```

Every backend feature follows `handler.go → service.go → repository.go` (+ `model.go`, `routes.go`):
handlers only parse/validate transport concerns, services hold business rules, repositories hold all SQL.
Domain errors are typed (`internal/platform/errors`) and carry their HTTP status, so every endpoint answers with the same envelope:

```json
{ "error": "human readable message", "code": "machine_readable_code" }
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the data model, matching algorithm, realtime design and security model.

## Quick start (Docker)

Prerequisites: Docker, Node.js 20+.

```bash
cp .env.example .env
# put a strong secret in .env, e.g.: JWT_SECRET=$(openssl rand -base64 48)
docker compose up --build -d
curl http://localhost:18080/health          # {"status":"ok"}

# optional: 24 demo profiles around Paris that already like you
docker compose exec api ./seed -count 24 -lat 48.8566 -lng 2.3522 -like-email you@example.com
```

Then start the app:

```bash
cd apps/mobile
npm ci
npm run web            # browser (needs ALLOWED_ORIGINS=http://localhost:8081 in .env for CORS)
npm run start          # Expo Go / simulators
```

On a **physical phone**, `localhost` is the phone itself: start Expo with your computer's LAN address:

```bash
EXPO_PUBLIC_API_URL=http://192.168.1.20:18080 npx expo start   # or: npm run start:phone (auto-detects the LAN IP)
```

If port 18080 is taken on your machine, change the host side of `18080:8080` in `docker-compose.yml`, and use the same port in `EXPO_PUBLIC_API_URL`.

## Local development

### API without Docker

```bash
# a Postgres 16 database is required, e.g. only the db container:
docker compose up -d postgres
cd services/api
export DATABASE_URL='postgresql://app:app@localhost:5432/app?sslmode=disable'
export JWT_SECRET="$(openssl rand -base64 48)"
go run ./cmd/api            # listens on :8080 (PORT), migrations run automatically
```

Without SMTP settings, password-reset codes are printed in the API log (`"event":"dev_mail"`).

### Mobile app

```bash
cd apps/mobile
npm ci
EXPO_PUBLIC_API_URL=http://localhost:8080 npm run start
```

Android emulators reach the host through `10.0.2.2`; this is the default in development when `EXPO_PUBLIC_API_URL` is not set.

## Environment variables

All variables are documented in [`.env.example`](.env.example).

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
| `JWT_SECRET` | yes | — | 32+ random chars. Signs access tokens, media URLs, reset codes. Placeholder values are rejected at boot. |
| `DATABASE_URL` | yes | — | Postgres connection string |
| `PORT` | no | `8080` | API port |
| `UPLOAD_DIR` | no | `./data/uploads` | Where photos are stored (`/data/uploads` volume in Docker) |
| `ALLOWED_ORIGINS` | no | empty | CORS allow-list for browser clients (native apps don't need it) |
| `TRUSTED_PROXIES` | no | empty | Reverse proxies whose `X-Forwarded-For` is trusted (correct client IPs for rate limiting) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | no | — | Transactional e-mail for password recovery. `SMTP_FROM` is required when `SMTP_HOST` is set. |
| `APP_ENV` | no | `development` | `production` disables the demo seed |
| `EXPO_PUBLIC_API_URL` | mobile | dev fallback | API base URL baked into the app build (public, never a secret) |

No secret is ever shipped in the mobile bundle: `EXPO_PUBLIC_*` values are public by design.

## Database & migrations

Migrations live in `services/api/internal/platform/db/migrations` and are embedded in the binary. At startup the API applies, in order and each in its own transaction, every migration not yet recorded in `schema_migrations` (guarded by a Postgres advisory lock so several replicas can start together).

| Migration | Content |
| --- | --- |
| `001_init.sql` | users, sessions, password_resets, profiles, preferences, interests, user_interests, photos, swipes, matches, match_members, messages, blocks, reports, notifications — with foreign keys, cascades, CHECK constraints, unique constraints and indexes |
| `002_interests_catalog.sql` | the catalog of 42 selectable interests (reference data) |

To add a change, create `003_<name>.sql`; never edit an applied migration.

> Upgrading from the former `go-react-saas` boilerplate: its schema is incompatible and is detected at boot. Reset the database (`docker compose down -v`) before starting Lueur.

## Demo data (seed)

```bash
cd services/api
go run ./cmd/seed -count 24 -lat 45.764 -lng 4.8357 -spread-km 10   # around Lyon
go run ./cmd/seed -count 24 -like-email you@example.com             # half of them like you -> instant matches
go run ./cmd/seed -purge                                            # remove every demo profile and its photos
```

Demo data is kept clearly apart from real data: demo accounts use the reserved `@demo.lueur.invalid` domain, every bio starts with `[Demo profile]`, photos are abstract generated images (no real faces), and the command refuses to run with `APP_ENV=production`. All demo accounts share the password `demo-password-1`.

## Tests & quality

One command runs everything that does not need a browser:

```bash
DATABASE_URL_TEST='postgresql://app:app@localhost:5432/app?sslmode=disable' \
E2E_API_URL=http://localhost:18080 \
scripts/qa.sh
```

| Suite | Command | Covers |
| --- | --- | --- |
| Go unit tests | `cd services/api && go test ./...` | password/email policy, profile & preference validation, age rules, geo rounding, image validation/EXIF/re-encoding, signed URLs, storage path safety, rate limiter, JWT strictness, realtime tickets/hub, chat & discovery services |
| Go integration tests | same, with `DATABASE_URL_TEST` set | auth lifecycle (refresh rotation, logout revocation), password reset (single-use, lockout, cooldown), onboarding & photos, signed media, discovery filters, like → match → chat → read receipts, third-party access denied, unmatch, simultaneous mutual likes (exactly one match), block & report, account deletion (rows + files + live sockets), rate limiting, WebSocket delivery |
| Mobile checks | `cd apps/mobile && npm run typecheck && npm run lint && npm run format:check && npm test` | TypeScript strict, ESLint, Prettier, Jest (API client refresh logic, validation, formatting) |
| API smoke | `npm run e2e:smoke` (with `E2E_API_URL`) | register → profile → photo → discovery → like → match → chat → read → block → delete against a running API |
| Web UI E2E | `npm run build:web`, serve `dist/` (e.g. `python3 -m http.server 8090`), then `E2E_WEB_URL=http://localhost:8090 npm run e2e:web` | Real browser (Playwright/Chromium): sign up → onboarding with photo upload & geolocation → discovery → like → match screen → chat → realtime reply → "Seen" receipt → report → account deletion. Screenshots in `apps/mobile/e2e/.output/` |

CI (`.github/workflows/ci.yml`) runs the API job (with a Postgres service and `-race`), the mobile job, the end-to-end job (API + web build + Playwright) and a Docker image job.

## Building & deployment

**API**: `docker build -t lueur-api ./services/api` produces a ~45 MB image running as a non-root user, containing the `api` and `seed` binaries. Run it with `DATABASE_URL`, `JWT_SECRET`, and a persistent volume on `/data/uploads`. Put it behind a TLS-terminating reverse proxy, set `TRUSTED_PROXIES` to that proxy and `ALLOWED_ORIGINS` to your web origin if you ship the web client. The server shuts down gracefully on SIGTERM.

**Mobile**: use EAS Build (`npx eas build`) with `EXPO_PUBLIC_API_URL` pointing to the HTTPS API. Bundle identifiers are set in `apps/mobile/app.json` (`app.lueur.mobile`), and permission strings (photos, approximate location) are configured there; Android requests coarse location only.

**Web**: `npm run build:web` produces a static site in `apps/mobile/dist`, deployable to any static host.

Production checklist: strong `JWT_SECRET`, managed Postgres with backups, persistent (or object) storage for photos, SMTP configured, HTTPS only, `APP_ENV=production`.

## API reference

All endpoints except auth, `/health` and signed media require `Authorization: Bearer <accessToken>`.

| Method & path | Description |
| --- | --- |
| `GET /health` | Liveness + database ping |
| `POST /auth/register`, `POST /auth/login` | `{email, password}` → `{accessToken, refreshToken, user}` |
| `POST /auth/refresh`, `POST /auth/logout` | `{refreshToken}`; refresh rotates the token |
| `POST /auth/password/forgot` | `{email}` → always 202 (no account enumeration) |
| `POST /auth/password/reset` | `{email, code, newPassword}`; revokes every session |
| `GET /me` · `POST /me/password` · `DELETE /me` | current account · change password · delete account (`{password}`) |
| `GET/PUT /me/profile` | own profile (with completeness) · update all editable fields |
| `PUT /me/preferences` | `{interestedIn, ageMin, ageMax, maxDistanceKm}` |
| `GET /interests` · `PUT /me/interests` | catalog · `{interestIds}` (max 10) |
| `PUT/DELETE /me/location` | `{latitude, longitude}` (stored rounded to ~1 km) · forget |
| `PUT /me/privacy` | `{isVisible, showDistance}` |
| `GET/POST /me/photos` · `PUT /me/photos/order` · `PUT/DELETE /me/photos/:id` | list · upload (multipart `photo`) · reorder · replace / delete |
| `GET /media/photos/:id?exp&sig` | signed, expiring photo URL (returned by the API, no bearer needed) |
| `GET /profiles/:userId` | public profile card (404 if blocked / not visible) |
| `GET /discovery/candidates?limit=` | ranked candidates |
| `POST /discovery/swipes` | `{targetUserId, action: like|pass}` → `{matched, match}` |
| `DELETE /discovery/passes` | let passed profiles appear again |
| `GET /matches?cursor=` · `GET /matches/:id` · `DELETE /matches/:id` | conversations · one match · unmatch |
| `GET /matches/:id/messages?before=&limit=` · `POST /matches/:id/messages` · `POST /matches/:id/read` | history (newest first) · send `{body}` · mark as read |
| `GET/POST /blocks` · `DELETE /blocks/:userId` · `POST /reports` | block list · block · unblock · report `{userId, reason, details}` |
| `GET /notifications?cursor=` · `GET /notifications/unread-count` · `POST /notifications/:id/read` · `POST /notifications/read-all` | activity feed |
| `POST /realtime/ticket` · `GET /realtime?ticket=` | one-time 30 s ticket · WebSocket (events: `message.new`, `message.read`, `match.new`, `match.ended`, `notification.new`, `notification.unread`) |

## Key technical decisions

- **Kept the existing stack** (Go/Gin/pgx/Postgres + Expo/React Query) and its feature-first layout; replaced only what did not fit a dating product: billing (Stripe — the app is free), multi-tenant organizations, posts/comments/votes and the public user directory (it exposed e-mails) were removed.
- **Fresh, tracked migrations** instead of re-running idempotent SQL on every boot.
- **Match = conversation.** A match row (ordered user pair, unique) owns its messages; per-member read state lives in `match_members`. No separate conversations table needed.
- **Integrity in the database**: one swipe per pair (PK), one match per pair (ordered pair + unique), and a per-pair advisory lock so two simultaneous mutual likes create exactly one match (covered by a test).
- **Transparent ranking** (`internal/features/discovery/ranking.go`): mutual hard filters, then an additive score (already liked you, shared interests, recent activity, distance, daily jitter). The `Repository.Candidates` contract lets a smarter recommender replace it later.
- **Privacy by design**: coordinates rounded to a ~1 km grid before storage and never returned; distances rounded to whole km; photos re-encoded server-side (EXIF/GPS stripped); photos served through HMAC-signed expiring URLs; profiles hidden from blocked users both ways; reporting auto-blocks.
- **Realtime with plain WebSockets** and one-time tickets (no JWT in URLs or logs). Events only patch/invalidate the React Query cache; REST stays the source of truth, and the chat polls lightly when the socket is down.
- **Sessions are checked on every request** (one indexed query): logout, password change/reset and account deletion take effect immediately, not after the access token expires.
- **Account deletion is a hard delete**: cascades remove profile, photos (rows and files), swipes, matches, messages, notifications and sessions; live sockets are closed. Moderation reports are kept with the user reference nulled.
- **No unjustified dependencies**: rate limiting, image validation, EXIF orientation, PNG generation for tests and the action sheet are small in-repo implementations.

## Known limits & next steps

- The realtime hub and rate limiter are in-memory: run one API instance, or back them with Redis / Postgres `LISTEN/NOTIFY` to scale horizontally (interfaces are ready for it).
- Photos are stored on local disk; an S3-compatible backend can implement `storage.Storage`.
- Notifications are in-app (realtime + feed). OS push notifications (Expo push tokens) are a natural next step.
- Reports are stored for moderation but there is no moderation back-office yet.
- A signed photo URL already handed to a client stays valid until it expires (at most 2 hours).

## More documentation

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
- [CONTRIBUTING.md](CONTRIBUTING.md) · [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) · [CHANGELOG.md](CHANGELOG.md)
