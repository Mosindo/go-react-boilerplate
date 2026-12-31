# AGENTS.md - Meetsme

This repository is `Meetsme`, a free dating application built on the former `go-react-saas` boilerplate.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Meetsme is a 100% free dating app (decision of the founder):
- no subscription, no paywall, no paid boost, no artificial like limits, no mandatory ads
- "who liked me" is free for everyone
- rate limits exist only to stop abuse, never as product quotas

Platform packages (`internal/platform`) stay domain-agnostic; dating rules live in features.

Feature modules:
- auth (accounts, sessions, recovery, account deletion)
- profiles (profile, preferences, interests, approximate location, privacy)
- photos
- discovery (feed, swipes, matches, likes received)
- chat (match conversations, realtime)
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
  - `httpx/`, `apperr/`, `storage/`, `media/`, `geo/`, `mailer/`, `push/`, `realtime/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `discovery/`
  - `chat/`
  - `safety/`
  - `notifications/`

Other commands: `cmd/seed` (demo data, refuses production), `cmd/moderate` (reports).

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

Required indexes / constraints:
- `users.email` (unique)
- `swipes (swiper_id, target_id)` primary key, `swipes (target_id, created_at) WHERE like`
- `matches (user_a_id, user_b_id)` unique with `user_a_id < user_b_id`
- `conversation_participants (conversation_id, user_id)` and `(user_id, conversation_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)` unique
- `blocks (blocker_id, blocked_id)` and `(blocked_id, blocker_id)`

Migrations are append-only: never edit an applied file, add `NNN_name.sql`.

---

# TESTS

Before any backend delivery:

- `gofmt ./...`
- `go test ./...`
- `go build ./cmd/api`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`, `npm run format:check` and `npm test` healthy in `apps/mobile`
- Integration tests need `DATABASE_URL_TEST` (they are skipped without a database)

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/integration_test.go`):
- Health (`/health`)
- Auth (`/auth/*`, `/me`), password recovery, account deletion
- Profiles and privacy (`/me/profile`, `/me/preferences`, `/me/location`, `/profiles/:userId`)
- Photos (`/me/photos`, `/media/photos/:photoId`)
- Matching (`/discover`, `/swipes`, `/likes`, `/matches/:matchId`), including concurrent mutual likes and undo
- Chat (`/conversations`, `/conversations/:id/messages`) and its permissions, realtime (`/ws`)
- Safety (`/blocks`, `/reports`)
- Notifications (`/notifications`)

End-to-end: `npm run e2e:api` and `npm run e2e:web` in `apps/mobile` against a running API.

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
  - register and onboarding (profile, photo)
  - login
  - discover loads
  - like / mutual like produces a match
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
- Putting dating-specific logic into `internal/platform` packages
- Adding paid features, paywalls or artificial usage limits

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
