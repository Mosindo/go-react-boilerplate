# AGENTS.md - Accord

This repository is **Accord**, a free dating application (Go API + Expo app),
built from the former `go-react-saas` boilerplate at the founder's request.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

A modern dating app that is 100 % free for its members:
- no subscription, paywall, paid boost, artificial like limit or mandatory ads
- sign up, profile, photos, discovery, like/pass, mutual match, realtime chat,
  notifications, preferences, privacy, block/report, account deletion

Keep `internal/platform` domain-agnostic (config, db, middleware, media,
realtime, ratelimit, mailer...). Dating-specific language belongs in
`internal/features`.

Feature modules:
- auth
- profiles
- photos
- matching
- chat
- safety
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
  - `httpx/`, `media/`, `realtime/`, `ratelimit/`, `mailer/`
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

Privacy (dating-specific, mandatory):
- Never return e-mails, birthdates or coordinates of other members
- Store coordinates coarsened (~1 km); expose only blurred distances
- Re-encode uploaded images (strip EXIF/GPS); serve them via signed URLs
- Members must be 18+ (server-side check); demo data only outside production
- Chat is only possible between matched members with no block either way

Secrets:
- Never hardcode secrets
- Expected environment variables (see `.env.example`):
  - `DATABASE_URL`
  - `JWT_SECRET`
  - `PORT` (default `8080`)
  - `APP_ENV`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `UPLOAD_DIR`, `SMTP_*`

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email`
- `profiles (gender, birthdate)`, `profiles (latitude, longitude)`
- `swipes (swiper_id, target_id)` (PK), `swipes (target_id, action, swiper_id)`
- `matches (user_low_id, user_high_id)` (unique)
- `blocks (blocker_id, blocked_id)` (PK), `blocks (blocked_id, blocker_id)`
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)` (unique)

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (must be empty) and `go vet ./...`
- `DATABASE_URL_TEST=... go test -race ./...`
- `go build ./cmd/api ./cmd/seed`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`,
  `npm run lint`, `npm run format:check` and `npm test` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/cmd/api/main_integration_test.go`):
- Health (`/health`)
- Auth lifecycle, session revocation, recovery, account deletion
- Profiles, preferences, location privacy
- Photos (upload security, ordering, signed URLs)
- Discovery → like → match (incl. concurrent likes) → chat → read receipts
- Permissions (outsiders cannot read/write conversations), block, report
- Realtime delivery, rate limiting

End-to-end: `npm run e2e:smoke` (API) and `npm run e2e:web` (Playwright UI).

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
  - register + onboarding (profile, photo)
  - discovery loads
  - like → match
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
- Product-specific naming inside `internal/platform`
- Reintroducing paid features, paywalls or like limits (the product is free)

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
