# AGENTS.md - Lueur

This repository is **Lueur**, a free dating application (Go API + Expo app), built on what was the
`go-react-saas` boilerplate. The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

A dating app that is 100% free for its users: no subscription, no paywall, no paid boost, no artificial
like limit, no mandatory ads. Never reintroduce monetisation features without an explicit founder decision.

Core modules:
- auth (sessions, password reset, account deletion)
- profiles (profile, preferences, interests, privacy settings, approximate location)
- photos (upload, re-encoding, ordering, signed media URLs)
- discovery (eligibility, ranking, swipes, matching)
- matches (conversations, messages, read receipts)
- safety (blocks, reports)
- notifications
- realtime (WebSocket fan-out, platform layer)

Privacy rules: never expose e-mail, birthdate, exact coordinates or another user's photos without
authorisation; distances are rounded; location is stored rounded to ~1 km.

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

`cmd/api/main.go` (API), `cmd/seed/main.go` (demo data)  
`internal/`
- `platform/`
  - `config/`
  - `db/`
  - `middleware/`
  - `logger/`
  - `handlers/` (health)
  - `httpx/` (shared JSON errors and param validation)
  - `authtoken/`, `media/`, `storage/`, `imaging/`, `mailer/`, `realtime/`
- `app/` (composition root used by `cmd/api` and integration tests)
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `discovery/`
  - `matches/`
  - `safety/`
  - `notifications/`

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
- `swipes (swiper_id, target_id)` (primary key) and `swipes (target_id, swiper_id) WHERE like`
- `matches (user_a_id, user_b_id)` (unique)
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)` (unique)
- `blocks (blocker_id, blocked_id)` and `blocks (blocked_id, blocker_id)`

---

# TESTS

Before any backend delivery:

- `gofmt ./...`
- `go test ./...`
- `go build ./cmd/api`
- Frontend/API changes must also keep `npm ci` and `npx tsc --noEmit` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests (`services/api/internal/app/app_integration_test.go`, need `DATABASE_URL_TEST`) to keep healthy:
- Health (`/health`)
- Auth (`/auth/*`, `/me`, password reset, account deletion)
- Profiles and photos (`/profile/me*`, `/media/photos/:id`)
- Discovery and matching (`/discovery`, `/swipes`)
- Chat and permissions (`/matches/*`)
- Realtime (`/realtime/ticket`, `/realtime`)
- Safety (`/blocks`, `/reports`)
- Notifications (`/notifications`, `/badges`)

---

# NETWORK AND MOBILE

Mandatory rules to avoid recurring environment issues:

- Never use `localhost` for tests on a physical phone.
- Use `EXPO_PUBLIC_API_URL=http://<LAN_IP>:<PORT_HOST_API>`.
- Verify no local service is hijacking the API port before calling the app "ready":
  - `docker compose ps`
  - `netstat -ano | findstr :<PORT_HOST_API>`
  - `curl http://<LAN_IP>:<PORT_HOST_API>/health`
- If a conflict is detected, change the Docker host port (example: `18080:8080`) and align:
  - `docker-compose.yml`
  - mobile API fallback
  - startup scripts
  - README
- A frontend is only "ready" after a real smoke test:
  - register
  - onboarding (profile + photo)
  - discovery loads
  - like -> match
  - chat send/read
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
- Adding paid features, paywalls or ads without an explicit founder decision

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
