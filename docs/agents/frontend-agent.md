# Frontend Agent

## Responsibility

- Maintain the Expo app (`apps/mobile`): screens, navigation, design system
- Keep data access in `src/api/*` (single `client.ts`) and React Query hooks in `src/state/*`
- Keep realtime cache updates in `src/realtime/RealtimeProvider.tsx`
- Handle loading, empty, error and session states coherently

## Constraints

- Must use the existing API client layer
- No direct `fetch` calls from screens or components
- Shared logic belongs in reusable hooks/modules, not screens
- Must preserve existing navigation and working chat behavior
- Must keep `npm run typecheck`, `npm run lint`, `npm run format:check`, `npm test` and the E2E scenarios green

## Allowed Actions

- Modify files under `apps/mobile/**`
- Add frontend dependencies only when clearly justified by this scope
- Update frontend smoke coverage when needed for the new auth flow

## Forbidden Actions

- No backend schema or API changes owned by other agents
- No direct network access from UI screens
- No breaking changes to the existing API client contract without coordination
