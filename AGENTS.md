# AGENTS.md - Lueur

This repository is `Lueur`, a free dating application (Expo app + Go API) built
from the former `go-react-saas` boilerplate.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

A modern dating app that is 100 % free for its members:
- no subscription, paywall, paid boost, artificial like limit or mandatory ads
- every essential feature available to everyone (including "who liked me")

Core modules:
- auth (accounts, sessions, recovery, account deletion)
- profiles (profile, preferences, location, privacy, interests)
- photos
- discovery (feed, like/pass, matching)
- matches (conversations / chat)
- safety (blocks, reports)
- notifications
- realtime (WebSocket)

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
  - `authn/`, `httpx/`, `storage/`, `realtime/`, `geo/`, `mailer/`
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
- Validate file metadata and upload constraints (content sniffing, size, dimensions, re-encoding)
- Never expose another member's email, birthdate or coordinates

Privacy:
- Location is rounded (~1 km) before storage; only approximate distances are returned
- Account deletion must erase all personal data and files

Secrets:
- Never hardcode secrets
- Expected environment variables:
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)
  - optional: `APP_ENV`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `SMTP_*`

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email`
- `swipes (swiper_id, target_id)` (primary key) and `swipes (target_id, created_at)` for likes received
- `matches (user_a_id, user_b_id)` (unique) and `matches (user_b_id)`
- `messages (match_id, created_at)`
- `notifications (user_id, created_at)`
- `blocks (blocker_id, blocked_id)` and `blocks (blocked_id)`

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (must be empty) and `go vet ./...`
- `go test ./...` with `DATABASE_URL_TEST` pointing to a throwaway database
- `go build ./cmd/api` and `go build ./cmd/seed`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`,
  `npm run format:check`, `npm test` and `npm run build:web` healthy in `apps/mobile`
- User-facing flow changes: run `npm run e2e:web` (see README)

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/integration_test.go`):
- Health (`/health`)
- Auth (`/auth/*`, `/me`, recovery, account deletion)
- Profiles and photos (`/me/*`, `/media/*`)
- Discovery and matching (`/discover`, `/swipes`, `/likes`)
- Chat and permissions (`/matches/*`, `/ws`)
- Safety (`/blocks`, `/reports`)
- Notifications (`/notifications`)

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
  - `docker-compose.yml` (`API_HOST_PORT`)
  - mobile API fallback
  - startup scripts
  - README
- A frontend is only "ready" after a real smoke test:
  - register and complete onboarding (photo, location)
  - discover profiles, like, get a match
  - chat send/read (real time)
  - notifications read flow
  - block/report and account deletion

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
- Reintroducing paid features, paywalls or ads without approval
- Exposing private member data (email, birthdate, coordinates) in public payloads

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
