# AGENTS.md - Lueur

This repository is **Lueur**, a free dating app built on the former `go-react-saas` boilerplate.
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

Lueur lets two adults create an account and profile, add photos, discover profiles,
like or pass, match on mutual interest, chat in real time, receive notifications,
manage preferences and privacy, block or report someone, and delete their account.

The product is 100 % free: no subscription, no paywall, no paid boost, no artificial
like limit, no locked essential feature, no mandatory ads. Rate limits exist only
against abuse.

Core modules (`services/api/internal/features`):
- auth
- profiles
- photos
- discovery
- matching
- chat
- safety
- notifications
- realtime

Keep `internal/platform` domain-agnostic.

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
  - `discovery/`
  - `matching/`
  - `chat/`
  - `safety/`
  - `notifications/`
  - `realtime/`

Composition root: `internal/app/app.go`.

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
  - `APP_ENV`, `UPLOAD_DIR`, `ALLOWED_ORIGINS`, `TRUSTED_PROXIES`, `SMTP_*`

Privacy:
- Never expose e-mails, birthdates or coordinates of other members
- Store location rounded (~1 km) and return only rounded distances
- Photos are re-encoded (metadata stripped) and served through signed, expiring URLs
- Authorization for chat, profiles and photos is enforced server-side

---

# PERFORMANCE

- Use a single shared DB pool
- No DB connection per request
- No N+1 queries
- Prefer explicit pagination on list endpoints
- Keep common API paths O(n) over page size

Required indexes:
- `users.email` (unique)
- `swipes (to_user_id, action, created_at)`
- `matches` unique ordered pair `(user_a_id, user_b_id)`
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, created_at)`
- `profiles (gender, birthdate) WHERE is_visible`

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (must be empty)
- `go vet ./...`
- `go test ./...` (with `DATABASE_URL_TEST` pointing to a disposable database)
- `go build ./cmd/api ./cmd/seed`
- Frontend/API changes must also keep `npm ci`, `npm run lint`, `npm run typecheck`,
  `npm test` and `npm run format:check` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy (`services/api/internal/app`):
- Health (`/health`)
- Auth (`/auth/*`, `/me`), password reset, account deletion
- Profiles & photos (`/me/profile`, `/me/preferences`, `/me/photos`, `/media/photos/:id`)
- Discovery & matching (`/discovery`, `/swipes`, `/likes/received`, `/matches/:id`)
- Chat (`/conversations`, `/conversations/:id/messages`, `/conversations/:id/read`)
- Safety (`/blocks`, `/reports`), notifications (`/notifications`, `/me/badges`)
- Realtime (`/realtime/ticket`, `/realtime/ws`)

Browser E2E (`apps/mobile/e2e/web-flow.js`): sign up → onboarding → discovery →
like → match → chat → block → delete account.

---

# NETWORK AND MOBILE

Mandatory rules to avoid recurring environment issues:

- Never use `localhost` for tests on a physical phone.
- Use `EXPO_PUBLIC_API_URL=http://<LAN_IP>:<PORT_HOST_API>`.
- Verify no local service is hijacking the API port before calling the app "ready":
  - `docker compose ps`
  - `netstat -ano | findstr :<PORT_HOST_API>`
  - `curl http://<LAN_IP>:<PORT_HOST_API>/health`
- If a conflict is detected, change the Docker host port (`API_HOST_PORT` in `.env`) and align:
  - `docker-compose.yml`
  - mobile API fallback
  - startup scripts
  - README
- A frontend is only "ready" after a real smoke test:
  - register and onboarding (with a photo)
  - login
  - discovery loads, like / pass
  - match, chat send/read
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
- Domain-specific logic inside `internal/platform`
- Paywalls, paid features or artificial limits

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
