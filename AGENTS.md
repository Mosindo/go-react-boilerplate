# AGENTS.md - Hearth

This repository contains **Hearth**, a 100% free dating application (Go API + Expo app),
built on the former `go-react-saas` boilerplate. The founder explicitly requested this
pivot to a single product vertical.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Two adults can: create an account, build a profile with photos, discover nearby
compatible profiles, like or pass, match when interest is mutual, chat in real time,
receive notifications, manage preferences and privacy, block or report someone, and
delete their account.

Non-negotiable product rules:
- 100% free: no subscription, paywall, paid boost, artificial like limit or mandatory ads
- adults only (18+), enforced server-side
- never expose email, birthdate or precise location of a member

Core modules:
- auth (incl. account recovery and deletion)
- profiles (profile, preferences, location, privacy, interests)
- photos
- matching (discovery, likes, matches)
- chat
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
  - `httpx/`, `storage/`, `media/`, `realtime/`, `mailer/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `matching/`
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
- Expected environment variables (see `.env.example`):
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)
  - optional: `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `APP_ENV`, `SMTP_*`

Privacy:
- Store locations rounded (~1 km); only return rounded distances
- Re-encode uploaded photos (strip EXIF/GPS) and serve them through signed URLs
- Authorization checks return 404 for resources the caller does not own

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes / constraints:
- `users.email`
- `likes (liker_user_id, liked_user_id)` primary key, `likes (liked_user_id, action, created_at)`
- `matches (user_a_id, user_b_id)` unique with `user_a_id < user_b_id`
- `photos (user_id, position)` unique
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `blocks (blocker_user_id, blocked_user_id)`, `blocks (blocked_user_id, blocker_user_id)`

---

# TESTS

Before any backend delivery:

- `gofmt ./...`
- `go test ./...`
- `go build ./cmd/api`
- Frontend/API changes must also keep `npm ci` and `npx tsc --noEmit` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/main_integration_test.go`):
- Health (`/health`)
- Auth (`/auth/register`, `/auth/login`, `/me`, recovery, account deletion)
- Profiles and photos (`/me/profile`, `/me/preferences`, `/me/location`, `/me/photos`)
- Matching (`/discover`, `/likes`, `/likes/received`, `/matches`), including concurrent mutual likes
- Chat (`/conversations/:id/messages`, `/conversations/:id/read`, `/ws`) and outsider access
- Safety (`/blocks`, `/reports`) and notifications (`/notifications`)

Frontend: `npm run typecheck`, `npm run lint`, `npm test`; end-to-end: `npm run e2e:api`, `npm run e2e:web`.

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
  - mobile API fallback (`apps/mobile/src/api/config.ts`)
  - startup scripts
  - README
- A frontend is only "ready" after a real smoke test:
  - register
  - onboarding (photo + location)
  - discover loads
  - like / match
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
