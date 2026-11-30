# AGENTS.md - Lueur

This repository is `Lueur`, a free dating application (Expo mobile/web client + Go API).
It was built on top of the former `go-react-saas` boilerplate; the architecture must remain scalable,
secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Lueur is a dating application that is 100% free for its members:
- no subscription, no paywall, no paid boost, no artificial like quota, no mandatory ads
- anti-abuse rate limits are allowed; product quotas are not

Core modules:
- auth (accounts, sessions, recovery, account deletion)
- profiles (profile, preferences, interests, approximate location)
- photos
- discovery (feed, ranking, swipes, matches, likes received)
- chat (conversations = matches, messages, read state)
- notifications
- safety (blocks, reports)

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
  - `apperr/`, `httpx/`, `ratelimit/`, `storage/`, `imaging/`, `media/`, `mailer/`, `realtime/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `discovery/`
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
- Expected environment variables (see `.env.example`):
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)
  - `APP_ENV`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `SHOW_DEMO_PROFILES`, `SMTP_*`

Privacy:
- Never store or return exact coordinates (round to 2 decimals, expose approximate distance only)
- Re-encode every uploaded image (strips EXIF)
- Non-members of a conversation get 404

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email` (unique)
- `swipes (swiper_id, target_id)` (primary key) and `swipes (target_id, created_at) WHERE action = 'like'`
- `matches (user_a_id, user_b_id)` (unique) and `match_members (user_id, match_id)`
- `messages (match_id, created_at, id)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)` (unique)
- `blocks (blocked_id, blocker_id)`

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (empty)
- `go vet ./...`
- `go test ./...` with `DATABASE_URL_TEST` pointing to a disposable database
- `go build ./cmd/api`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`, `npm run format:check`
  and `npm test` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/main_integration_test.go`):
- Health (`/health`)
- Auth (`/auth/*`, `/me`)
- Profiles and photos (`/profile`, `/photos`, `/media/photos`)
- Discovery and matching (`/discover`, `/swipes`, `/likes`)
- Chat (`/conversations`, `/conversations/:matchId/messages`, `/matches/:matchId`)
- Realtime (`/realtime`)
- Safety (`/blocks`, `/reports`)
- Notifications (`/notifications`)

End-to-end: `node scripts/smoke-api.mjs` and `npm run e2e` in `apps/mobile`.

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
  - register and complete onboarding (profile + photo)
  - discover and like
  - match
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
- Introducing paid features, paywalls or artificial quotas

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
