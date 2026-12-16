# AGENTS.md - Meetsme

This repository is Meetsme, a 100% free dating app built on the former `go-react-saas` boilerplate (pivot explicitly requested by the founder).
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Two people can create an account, build a profile with photos, discover profiles, like or pass,
match when the interest is mutual, chat in real time, receive notifications, manage preferences
and privacy, block or report someone, and delete their account.

The product is free: no subscription, paywall, paid boost, artificial like limit or mandatory ads.
Keep platform code (`internal/platform`, mobile `src/ui`, `src/api`) free of product-specific logic.

Core modules:
- auth
- profiles
- photos
- discovery
- matching
- chat
- safety (blocks, reports)
- notifications
- realtime

---

# OFFICIAL STACK

## Frontend
- React / React Native (Expo)
- TypeScript
- Simple navigation / routing
- REST API

## API
- Go
- Gin
- PostgreSQL
- pgxpool
- JWT (HS256)
- No ORM
- No implicit magic

## Infra
- Docker
- Docker Compose

---

# BACKEND ARCHITECTURE

Target structure:

`cmd/api/main.go`  
`internal/`
- `platform/`
  - `config/`
  - `db/`
  - `middleware/`
  - `logger/`
  - `errors/`
  - `httpx/`, `ratelimit/`, `geo/`, `media/`, `mailer/`, `realtime/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `discovery/`
  - `matching/`
  - `chat/`
  - `safety/`
  - `notifications/`
  - `realtime/`

Each feature should contain:
- `handler.go`
- `service.go`
- `repository.go`
- `model.go`
- `routes.go`

Rules:
- No mixing `net/http` and Gin
- Only one HTTP server
- Thin handlers
- Business logic outside handlers
- No SQL in handlers
- Shared concerns belong in `platform`
- Domain concerns belong in `features`
- Never break existing modules while extending the platform
- Respect the Go backend structure: `handler -> service -> repository`
- Respect the frontend API client abstraction; no direct network access from UI code

---

# SECURITY REQUIREMENTS

JWT:
- SigningMethodHMAC
- Alg() == HS256
- Expiration is mandatory
- Strict claim validation

Passwords:
- bcrypt
- Never store passwords in plain text

User input:
- Strict validation
- Trim and normalize email
- Validate pagination, filters, and sort inputs
- Validate file metadata and upload constraints

Secrets:
- Never hardcode secrets
- Expected environment variables:
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email` (unique)
- `swipes (swiper_id, target_id)` (primary key) and reverse likes `(target_id, swiper_id)`
- `matches (user_a_id | user_b_id, last_activity_at)`
- `messages (match_id, created_at)` and unread `(recipient_id, match_id)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)`
- `blocks (blocked_id, blocker_id)`

---

# TESTS

Before any backend delivery:

- `gofmt ./...`
- `go test ./...`
- `go build ./cmd/api`
- Frontend/API changes must also keep `npm ci` and `npx tsc --noEmit` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/integration_test.go`, needs `DATABASE_URL_TEST`):
- Health (`/health`)
- Auth (`/auth/register`, `/auth/login`, `/auth/refresh`, `/auth/password/*`, `/me`)
- Profiles and photos (`/profile/me`, `/profile/me/photos`, `/media/photos/:id`)
- Discovery and matching (`/discovery`, `/swipes`, `/matches`)
- Chat (`/matches/:matchId/messages`, `/matches/:matchId/read`) and permissions
- Safety (`/blocks`, `/reports`), notifications (`/notifications`), realtime (`/realtime`)
- Full gate: `./scripts/qa.sh`; E2E: `apps/mobile/e2e/api-smoke.js`, `apps/mobile/e2e/web-critical-flow.js`

---

# NETWORK AND MOBILE

Mandatory rules to avoid recurring environment issues:

- Never use `localhost` for tests on a physical phone.
- Use `EXPO_PUBLIC_API_URL=http://<LAN_IP>:<PORT_HOST_API>`.
- Verify no local service is hijacking the API port before calling the app "ready":
  - `docker compose ps`
  - `netstat -ano | findstr :<PORT_HOST_API>`
  - `curl http://<LAN_IP>:<PORT_HOST_API>/health`
- If a conflict is detected, change the Docker host port (`API_HOST_PORT` in `.env`) and align:
  - `docker-compose.yml`
  - mobile API fallback (`apps/mobile/src/api/client.ts`)
  - startup scripts (`apps/mobile/scripts/start-phone.js`)
  - README
- A frontend is only "ready" after a real smoke test:
  - register and onboarding (profile, photo)
  - login
  - discovery loads, like/pass
  - match
  - chat send/read (realtime)
  - notifications read flow

---

# AGENT EXECUTION RULES

1. Propose a plan before substantial work.
2. Wait for validation when the task has non-obvious tradeoffs.
3. Apply changes through incremental patches.
4. Do not overwrite a full file without explicit validation when a targeted patch is possible.
5. Provide:
   - full diff
   - full modified files if requested
   - build/test outputs
   - new dependencies
6. No new feature should be added while higher-priority agreed tasks remain unvalidated.

---

# FORBIDDEN

- Massive refactor without request
- Unjustified new dependency
- File deletion without validation
- Implicit architecture change
- Mixing `net/http` and Gin
- Product-specific logic in platform modules
- Paywalls, subscriptions or artificial limits

---

# DEFINITION OF DONE

A task is complete only if:
- code compiles
- tests pass
- critical scenario is verified
- runtime documentation reflects the actual repository state

---

# AGENT ROLE

The agent is an execution engineer.
Architecture and product decisions belong to the founder.
