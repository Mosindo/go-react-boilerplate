# Frontend Agent

## Responsibility

- Maintain the Expo client (`apps/mobile`) and its React Query hooks in `src/state/`
- Keep session handling in `src/store/session.ts` / `src/state/session.ts` and realtime in `src/realtime/`
- Connect hooks through the existing API client abstraction (`src/api/`)
- Handle loading, error, empty and session states coherently, in light and dark themes

## Constraints

- Must use the existing API client layer
- No direct `fetch` calls from screens or components
- Shared logic belongs in reusable hooks/modules, not screens
- Must preserve existing navigation and working chat behavior

## Allowed Actions

- Modify files under `apps/mobile/**`
- Add frontend dependencies only when clearly justified by this scope
- Update Jest tests and the end-to-end flows (`scripts/e2e-api.mjs`, `e2e/web`, `e2e/maestro`) when flows change

## Forbidden Actions

- No backend schema or API changes owned by other agents
- No direct network access from UI screens
- No breaking changes to the existing API client contract without coordination
