# AGENTS.md - Lueur

This repository is **Lueur**, a free dating application (Go API + Expo app) built on the former `go-react-saas` boilerplate.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Lueur is a modern dating app that is **100% free**: no subscription, no paywall,
no paid boosts, no artificial like limits, no locked essential feature, no mandatory ads.
Never introduce monetisation mechanics without an explicit founder decision.

Core modules:
- auth (sessions, password reset, account deletion)
- profiles (profile, preferences, privacy, interests)
- photos
- discovery (filtering + pluggable ranking)
- matches (swipes, matching, unmatch)
- chat (match-gated, realtime)
- moderation (blocks, reports)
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
  - `httpx/`
  - `ratelimit/`
  - `realtime/`
  - `storage/`
  - `mailer/`
- `features/`
  - `auth/`
  - `profiles/`
  - `photos/`
  - `discovery/`
  - `matches/`
  - `chat/`
  - `moderation/`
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
  - `APP_ENV`, `MEDIA_SIGNING_SECRET`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `SMTP_*`

Dating-specific rules (always server-side):
- Members must be 18+; birthdate is immutable once set.
- Exact coordinates are never returned; only rounded distances.
- Chat requires an existing match; blocked members never see each other.
- Uploaded images are sniffed, size-checked, re-encoded and served via signed URLs.

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email` (unique, normalized)
- `swipes (actor_id, target_id)` and `swipes (target_id, action, actor_id)`
- `matches (user_low_id, user_high_id)` unique
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)`
- `blocks (blocker_id, blocked_id)` and `blocks (blocked_id, blocker_id)`

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (must be empty) and `go vet ./...`
- `DATABASE_URL_TEST=... go test ./...` (integration tests need a dedicated database)
- `go build ./cmd/api ./cmd/seed`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`, `npm run format:check`, `npm test` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/integration_test.go`):
- Health, auth lifecycle, password reset
- Onboarding, profile validation, photos
- Discovery filters, like, match (including concurrent mutual likes)
- Chat permissions, read state, realtime delivery
- Block, report, account deletion

End-to-end: `npm run e2e:smoke` and `npm run e2e:web` in `apps/mobile`.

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
  - register and complete onboarding (photo, location, preferences)
  - login
  - discovery loads
  - like and match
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
- Adding paid features, paywalls, like limits or ads without founder approval
- Returning exact coordinates, emails or birthdates of other members from the API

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
