# AGENTS.md - Braise

This repository is **Braise**, a 100% free dating application built on the former `go-react-saas` boilerplate (the founder explicitly requested the dating product).
The architecture must remain scalable, secure, maintainable, and easy to evolve.

---

# PRODUCT GOAL

A dating app where two people can sign up, build a profile, discover compatible
people nearby, like or pass, match on mutual interest, chat in real time, receive
notifications, manage preferences and privacy, block or report someone, and
delete their account.

Non-negotiable: the app is entirely free. No subscription, paywall, paid boost,
artificial like limit, locked essential feature or mandatory ads.
Rate limits exist only to stop abuse and must stay far above normal usage.

Keep `internal/platform` domain-agnostic; product language belongs in `internal/features` and the mobile app.

Core modules:
- auth
- profiles
- photos
- discovery
- matching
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
  - `httpx/`, `storage/`, `imaging/`, `geo/`, `mailer/`, `realtime/`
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
- Validate uploads by content (sniffed type, size, dimensions) and re-encode images
- Age >= 18, checked server-side; birthdate is immutable once set

Privacy:
- Never return coordinates, emails or birthdates of other members
- Store coordinates coarsened (~1 km); expose approximate distances only
- Serve media only through signed, expiring URLs
- Non-members of a conversation get 404 on every conversation endpoint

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
- `users.email` (unique)
- `swipes (swiper_id, target_id)` (PK) and `swipes (target_id, swiper_id) WHERE action = 'like'`
- `matches (user_low_id, user_high_id)` (unique)
- `conversation_participants (conversation_id, user_id)`
- `messages (conversation_id, created_at)`
- `notifications (user_id, created_at)`
- `photos (user_id, position)` (unique)

---

# TESTS

Before any backend delivery:

- `gofmt -l .` (empty)
- `go vet ./...`
- `go test ./...` with `DATABASE_URL_TEST` set so integration tests run
- `go build ./cmd/api ./cmd/seed`
- Frontend/API changes must also keep `npm ci`, `npm run typecheck`, `npm run lint`, `npm run format:check` and `npm test` healthy in `apps/mobile`

If tests fail: fix them before continuing.

Integration tests to keep healthy:
- Health (`/health`)
- Auth (`/auth/*`, `/me`, password recovery, account deletion)
- Profiles and photos (`/me/profile`, `/me/preferences`, `/me/location`, `/me/photos`)
- Discovery and matching (`/discovery/candidates`, `/swipes`, concurrent likes)
- Chat (`/conversations`, `/conversations/:id/messages`, permissions)
- Safety (`/blocks`, `/reports`)
- Notifications (`/notifications`) and realtime (`/realtime`)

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
- A frontend is only "ready" after a real smoke test (`npm run e2e:smoke`, `npm run e2e:web`):
  - register
  - onboarding (profile, preferences, photo)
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
- Product-specific naming inside `internal/platform`
- Any paid feature, paywall or artificial usage limit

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
