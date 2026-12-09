# AGENTS.md - Lueur

This repository is `Lueur`, a free dating application built on the former `go-react-saas` boilerplate.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Lueur lets adults create a profile, discover compatible people nearby, like or pass, match when interest is mutual,
chat in real time, and stay safe (block, report, privacy controls, account deletion).

Non-negotiable product rules:
- 100% free: no subscription, paywall, paid boost, artificial like limit or mandatory ads
- adults only (age verified server-side from the birthdate)
- never expose exact location, coordinates, birthdate or email to other members
- every business rule is enforced server-side

Core modules:
- auth
- profiles (profile, preferences, interests, location)
- photos
- matching (discovery, likes, matches)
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
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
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
- Shared concerns belong in `platform` (config, db, middleware, authtoken, httpx, errors, storage, realtime, geo, mailer, logger)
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
- Validate file content (not extensions), dimensions and size; re-encode images to strip metadata
- Snap stored coordinates to a ~1 km grid; expose only approximate distances

Secrets:
- Never hardcode secrets
- Expected environment variables:
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)
  - `APP_ENV`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `SMTP_*` (see `.env.example`)

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email`
- `profiles (gender, birthdate)`
- `photos (user_id, position)`
- `swipes (swiper_id, target_id)` and likes by `target_id`
- `matches (user_a_id, user_b_id)`
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `blocks (blocker_id, blocked_id)`

---

# TESTS

Before any delivery run `./scripts/qa.sh` (with `DATABASE_URL_TEST` set), which covers:

- `gofmt`, `go vet`, `go test ./...`, `go build ./cmd/api ./cmd/seed`
- `apps/mobile`: `npm ci`, `npm run typecheck`, `npm run lint`, `npm run format:check`, `npm test`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/integration_test.go`):
- Health (`/health`)
- Auth (`/auth/*`, `/me`), password reset, account deletion
- Profiles and photos (`/profile*`, `/photos*`, `/media/photos/*`)
- Discovery and matching (`/discovery*`, `/matches/*`), including the concurrent mutual-like race
- Chat (`/conversations*`) and its permissions
- Safety (`/blocks*`, `/reports`) and notifications (`/notifications*`)
- Realtime (`/realtime`)

End-to-end: `npm run e2e:smoke` (API) and `npm run e2e:web` (browser) in `apps/mobile`.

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
  - login
  - onboarding (profile + photo)
  - discovery, like, match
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
- Introducing paid features, paywalls or like limits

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
