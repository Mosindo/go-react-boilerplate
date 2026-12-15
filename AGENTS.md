# AGENTS.md - Meetsme

This repository is **Meetsme**, a free dating application (Go API + Expo app)
built on the former `go-react-saas` boilerplate.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Meetsme is a 100% free dating app: no subscription, no paywall, no paid boost,
no artificial like limit, no mandatory ads. Core modules:
- auth (incl. account recovery and deletion)
- profiles (preferences, privacy, approximate location, interests)
- photos
- matching (discovery, swipes, matches)
- chat (realtime)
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
  - `handlers/` (health)
  - `httpx/`, `ratelimit/`, `storage/`, `media/`, `imaging/`, `realtime/`, `mailer/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `matching/`
  - `chat/`
  - `safety/`
  - `notifications/`
  - `realtime/` (WebSocket endpoint only)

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
- Expected environment variables (see `.env.example`):
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)
  - optional: `APP_ENV`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `SMTP_*`

Privacy:
- Never return coordinates, emails or birthdates of other members
- Store coordinates rounded (~1 km) and expose approximate distances only
- Photos are re-encoded server-side and served through signed URLs only

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email`
- `profiles (gender, birthdate)` (partial, discovery)
- `swipes (swiper_id, target_id)` (PK) and `swipes (target_id) WHERE like`
- `matches (user_a_id, user_b_id)` unique, `match_members (user_id)`
- `messages (match_id, created_at, id)`
- `notifications (user_id, created_at)`
- `blocks (blocked_id)`, `reports (reported_id, status)`

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (must print nothing) and `go vet ./...`
- `go test ./...` (with `DATABASE_URL_TEST` pointing to a disposable DB for integration tests)
- `go build ./cmd/api`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`, `npm run format:check` and `npm test` healthy in `apps/mobile`
- Flow changes: `npm run e2e:web` (see README)

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/main_integration_test.go`):
- Health (`/health`)
- Auth lifecycle and password recovery
- Profiles, preferences, privacy, location
- Photos (validation, limits, order, signed media)
- Critical journey: discovery → like → match → realtime chat → read → notifications
- Blocks, reports, account deletion, concurrent mutual likes, rate limiting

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
  - mobile API fallback (`apps/mobile/src/api/client.ts`)
  - startup scripts (`apps/mobile/scripts/start-phone.js`)
  - README
- A frontend is only "ready" after a real smoke test:
  - register / login
  - onboarding (profile, preferences, photo)
  - discovery loads, like / pass
  - match, chat send/read in realtime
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
- Adding paid features, paywalls or artificial limits (the product is free)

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
