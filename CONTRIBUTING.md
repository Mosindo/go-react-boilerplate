# Contributing

Thanks for contributing to Braise.

## Ground Rules

- Keep the product free: no paywalls, paid boosts, artificial like limits or mandatory ads.
- Enforce every business and privacy rule on the server; the client is never trusted.
- Keep shared platform code (`internal/platform`, `src/ui`, `src/api/client.ts`) free of feature logic.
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

For automated agent work, use the `codex/` prefix.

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
- Follow the existing project structure before introducing new patterns.

## Required Checks Before Pushing

Run these checks before pushing changes:

```bash
cd services/api
gofmt -l .            # must print nothing
go vet ./...
DATABASE_URL_TEST=postgres://... go test ./...
go build ./cmd/api ./cmd/seed
```

```bash
cd apps/mobile
npm run typecheck && npm run lint && npm run format:check && npm test
```

If the change touches integrated flows, also run the end-to-end scenarios
against a running API (see README, "Tests et qualité"):

```bash
npm run e2e:api
EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web && npm run e2e:web
```

## Documentation Expectations

- Keep `README.md` accurate for onboarding.
- Update `docs/ARCHITECTURE.md` when structure or module boundaries change.
- Record user-facing or release-relevant changes in `CHANGELOG.md`.
