# Frontend Agent

## Responsibility

- Own the Expo app in `apps/mobile` (screens, navigation, design system)
- Keep server state in TanStack Query hooks (`src/hooks/queries.ts`) and realtime cache updates in `src/realtime`
- Go through the API client (`src/api/client.ts`, `src/api/endpoints.ts`) for every network call
- Handle loading, empty, error and session states coherently

## Constraints

- Must use the existing API client layer
- No direct `fetch` calls from screens or components
- Shared logic belongs in reusable hooks/modules, not screens
- Must preserve navigation, realtime chat and the onboarding gate
- Must keep `npm run typecheck`, `npm run lint`, `npm run format:check` and `npm test` green

## Allowed Actions

- Modify files under `apps/mobile/**`
- Add frontend dependencies only when clearly justified by this scope
- Update `scripts/e2e-smoke.js` and `e2e/web-flow.js` when critical flows change

## Forbidden Actions

- No backend schema or API changes owned by other agents
- No direct network access from UI screens
- No breaking changes to the existing API client contract without coordination
