# AGENTS.md - Lueur

This repository is **Lueur**, a 100% free dating application built on top of the former
`go-react-saas` boilerplate (the founder explicitly requested this specialization).
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

A complete, free dating product: sign-up, profile with photos, discovery, likes,
reciprocal matches, realtime chat, notifications, privacy controls, blocking,
reporting and account deletion.

Non-negotiable product rules:
- no subscription, no paywall, no paid boost, no artificial like limit, no ads
- rate limits exist only as anti-abuse protection
- user safety and privacy come first (approximate distance only, 18+ only)

Core modules:
- auth
- profiles
- photos
- matching
- chat
- notifications
- safety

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
  - `httpx/`, `storage/`, `media/`, `urlsign/`, `mailer/`, `realtime/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `matching/`
  - `chat/`
  - `notifications/`
  - `safety/`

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
- `profiles (gender, birthdate) WHERE is_visible` and `profiles (latitude, longitude)`
- `swipes (swiper_user_id, target_user_id)` (PK) and `swipes (target_user_id, swiper_user_id) WHERE like`
- `matches (user_a_id, user_b_id)` (unique) and `matches (user_b_id, created_at)`
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)` (unique, deferrable)
- `blocks (blocker_user_id, blocked_user_id)` and reverse

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (must print nothing), `go vet ./...`
- `go test ./...` (integration tests need `DATABASE_URL` or `DATABASE_URL_TEST`)
- `go build ./cmd/api ./cmd/seed`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`,
  `npm run format:check` and `npm test` healthy in `apps/mobile`
- End-to-end: `npm run e2e:api` and `npm run e2e:web` against a running API

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/main_integration_test.go`):
- Health (`/health`)
- Auth (`/auth/*`, `/me`, password recovery and change, account deletion)
- Profiles and photos (`/me/profile`, `/me/preferences`, `/me/location`, `/me/photos`)
- Discovery and matching (`/discover`, `/swipes`, `/matches/:id`), including concurrent likes
- Chat (`/conversations`, `/conversations/:id/messages`, read receipts, permissions)
- Realtime (`/ws`)
- Notifications (`/notifications`)
- Safety (`/blocks`, `/reports`)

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
  - register and complete onboarding (with a photo)
  - login
  - discovery loads
  - like -> match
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
- Reintroducing paid features, paywalls or ads
- Exposing exact coordinates, birthdates or e-mails of other members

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
