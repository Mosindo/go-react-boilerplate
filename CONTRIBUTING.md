# Contributing

Thanks for contributing to Lueur, a free dating app.

## Ground Rules

- Lueur is free for its members: do not add paywalls, paid boosts, artificial limits or ads.
- Privacy and safety first: never expose private member data, validate everything server-side.
- Prefer incremental changes over broad refactors.
- Update documentation when behavior, architecture, or setup changes.

## Commit Message Conventions

Use Conventional Commits.

Examples:
- `feat(auth): add refresh token validation`
- `fix(chat): handle empty conversation state`
- `docs(readme): clarify local docker workflow`
- `chore(ci): cache Go build artifacts`

Recommended types:
- `feat`
- `fix`
- `docs`
- `refactor`
- `test`
- `chore`
- `build`
- `ci`

## Branch Naming Conventions

Use short, descriptive branch names:
- `feat/user-profiles`
- `fix/chat-pagination`
- `docs/architecture-update`
- `chore/ci-cache`

## Pull Request Workflow

1. Branch from the latest default branch.
2. Keep the scope focused on one logical change.
3. Update tests and documentation when needed.
4. Open a pull request with:
   - a short summary
   - the reason for the change
   - testing notes
   - screenshots or recordings for UI changes when useful
5. Address review feedback with follow-up commits rather than force-pushing away context unless requested.

## Coding Conventions

### Go

- Keep handlers thin.
- Keep business logic in services.
- Keep SQL in repositories.
- Use explicit types and clear error handling.
- Run `gofmt` on all edited Go files.
- Avoid adding dependencies unless clearly justified.

### React / React Native

- Use TypeScript.
- Keep screens focused on orchestration and UI.
- Move reusable UI into shared components.
- Keep API calls inside dedicated client modules.
- Keep state and persistence concerns isolated from presentational components.
- Follow the existing project structure (`src/features/<domain>`, `src/ui`, `src/api`) before introducing new patterns.
- No `any`; user-facing text in French; add `testID`s on elements used by the E2E test.

## Required Checks Before Pushing

Run these checks before pushing changes:

```bash
cd services/api
gofmt -l .            # must print nothing
go vet ./...
DATABASE_URL_TEST=postgresql://app:app@localhost:5432/app_test?sslmode=disable go test ./...
go build ./cmd/api ./cmd/seed
```

```bash
cd apps/mobile
npm run typecheck && npm run lint && npm run format:check && npm test && npm run build:web
```

If the change touches integrated flows, also run the API smoke test and the E2E journey
(see the "Tests et qualité" section of the README):

```bash
node scripts/smoke-api.mjs http://localhost:18080
cd apps/mobile && npm run e2e:web
```

## Documentation Expectations

- Keep `README.md` accurate for onboarding.
- Update `docs/ARCHITECTURE.md` when structure or module boundaries change.
- Record user-facing or release-relevant changes in `CHANGELOG.md`.
