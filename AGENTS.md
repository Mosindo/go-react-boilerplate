# AGENTS.md - Lueur

This repository is `Lueur`, a free dating application built on the former `go-react-saas` fullstack boilerplate.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Lueur is a 100% free dating app (no subscription, paywall, paid boost, artificial like limit or mandatory ads).
Members create an account and a profile (photos, age 18+, gender, bio, interests, preferences, coarse location),
discover compatible profiles, like or pass, match on mutual likes, chat in real time, receive notifications,
manage privacy, block or report someone, and delete their account with its data.

Core modules:
- auth (accounts, sessions, recovery, deletion)
- profiles (profile, preferences, privacy, location, interests)
- photos
- matching (discovery, swipes, matches)
- safety (blocks, reports)
- chat
- notifications

Shared platform code (`internal/platform`, `src/shared`) stays domain-agnostic.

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
  - `httpx/`, `ratelimit/`, `storage/`, `media/`, `realtime/`, `mailer/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `matching/`
  - `safety/`
  - `chat/`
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
- Validate uploads by content (JPEG/PNG/WebP), size and dimensions; re-encode images to strip metadata
- Users must be 18+; never expose emails, birthdates or coordinates of other members
- Chat requires an active match and no block; every business rule is enforced server-side

Secrets:
- Never hardcode secrets
- Expected environment variables:
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)
  - `APP_ENV`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `SMTP_*` (optional, see `.env.example`)

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email`
- `swipes (swiper_id, target_id)` (primary key) and likes received by target
- `matches (user_a_id, user_b_id)` unique + active matches per user
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)` unique
- `blocks (blocker_id, blocked_id)` and `blocks (blocked_id)`

---

# TESTS

Before any backend delivery:

- `gofmt ./...`
- `go test ./...`
- `go build ./cmd/api`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`, `npm run format:check` and `npm test` healthy in `apps/mobile`
- `./scripts/qa.sh` (or `scripts/qa.ps1`) runs the whole gate

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/main_integration_test.go`):
- Health (`/health`)
- Auth (`/auth/register`, `/auth/login`, `/me`, password recovery, account deletion)
- Profiles and photos (`/me/profile`, `/me/preferences`, `/me/location`, `/me/photos`)
- Discovery and matching (`/discovery`, `/swipes`, concurrent mutual likes)
- Chat (`/chats`, `/chats/:userId/messages`, read receipts, permissions)
- Safety (`/blocks`, `/reports`)
- Notifications (`/notifications`)
- Realtime (`/realtime/ticket`, `/realtime`)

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
  - `infra/docker-compose.yml`
  - mobile API fallback
  - startup scripts
  - README
- A frontend is only "ready" after a real smoke test (`npm run e2e:smoke`, `npm run e2e:web`):
  - register and onboarding (profile + photo)
  - discovery loads
  - like → match
  - chat send/read (realtime)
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
- Product-specific naming inside shared platform modules (`internal/platform`, `src/shared`)
- Paid features, paywalls or artificial usage limits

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
