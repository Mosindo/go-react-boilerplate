# Frontend Agent

## Responsibility

- Maintain the Accord mobile app (`apps/mobile`)
- Keep server state in TanStack Query and realtime updates in `state/realtime.tsx`
- Go through `src/api/*` for every network call
- Handle loading, empty, error and offline states on every screen

## Constraints

- Must use the existing API client layer
- No direct `fetch` calls from screens or components
- Shared logic belongs in reusable hooks/modules, not screens
- Must preserve navigation, onboarding gate and realtime chat behavior
- Must keep `npm run typecheck`, `lint`, `format:check` and `test` green

## Allowed Actions

- Modify files under `apps/mobile/**`
- Add frontend dependencies only when clearly justified by this scope
- Update `e2e/web-journey.js` when a critical flow changes

## Forbidden Actions

- No backend schema or API changes owned by other agents
- No direct network access from UI screens
- No breaking changes to the existing API client contract without coordination
