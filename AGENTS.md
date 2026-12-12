# AGENTS.md - Lueur

This repository is `Lueur`, a free dating app (Expo client + Go API) built on the former
`go-react-saas` boilerplate architecture.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

A 100% free dating app: no subscription, paywall, paid boost, artificial like limit or ads.
Rate limits exist only as abuse protection.

Core modules:
- auth (accounts, sessions, password reset, account deletion)
- profiles (profile, preferences, privacy, approximate location, interests)
- photos
- discovery (eligibility + ranking, likes/passes, matches)
- chat (conversations per match, realtime)
- safety (blocks, reports)
- notifications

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
  - `httpx/`, `realtime/`, `storage/`, `mailer/`, `geo/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `discovery/`
  - `chat/`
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
- `users.email`
- `messages (match_id, created_at)`
- `conversation_members (match_id, user_id)` and `(user_id, match_id)`
- `notifications (user_id, created_at)`
- `swipes (swiper_id, target_id)` and likes by target
- `matches (user_low, user_high)`
- `photos (user_id, position)`

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (must be empty) and `go vet ./...`
- `go test ./...` with `DATABASE_URL_TEST` pointing at a disposable database
- `go build ./cmd/api ./cmd/seed`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`, `npm test`
  and `npm run build:web` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/main_integration_test.go`):
- Health (`/health`)
- Auth (`/auth/*`, `/me`)
- Profiles and photos (`/me/profile`, `/me/photos`, `/media/photos/:id`)
- Discovery and matching (`/discovery`, `/discovery/swipes`)
- Chat (`/matches`, `/matches/:matchId/messages`) and realtime (`/realtime`)
- Safety (`/blocks`, `/reports`) and notifications (`/notifications`)
- Browser critical flow: `e2e/critical-flow.mjs`

---

# NETWORK AND MOBILE

Mandatory rules to avoid recurring environment issues:

- Never use `localhost` for tests on a physical phone.
- Use `EXPO_PUBLIC_API_URL=http://<LAN_IP>:<PORT_HOST_API>`.
- Verify no local service is hijacking the API port before calling the app "ready":
  - `docker compose ps`
  - `netstat -ano | findstr :<PORT_HOST_API>` (Windows) or `lsof -i :<PORT_HOST_API>` (macOS/Linux)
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
  - like → match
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
- Introducing paid features, paywalls or artificial limits
- Exposing exact user locations or unsigned photo URLs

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
