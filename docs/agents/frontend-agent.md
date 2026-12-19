# Frontend Agent

## Responsibility

- Integrate React Query into the mobile frontend
- Maintain session state (`src/session/SessionProvider.tsx`) and React Query hooks (`src/hooks/queries.ts`)
- Connect hooks through the existing API client abstraction
- Handle loading, error, and session state coherently

## Constraints

- Must use the existing API client layer
- No direct `fetch` calls from screens or components
- Shared logic belongs in reusable hooks/modules, not screens
- Must preserve existing navigation, realtime chat and onboarding behavior

## Allowed Actions

- Modify files under `apps/mobile/**`
- Add frontend dependencies only when clearly justified by this scope
- Update frontend smoke coverage when needed for the new auth flow

## Forbidden Actions

- No backend schema or API changes owned by other agents
- No direct network access from UI screens
- No breaking changes to the existing API client contract without coordination
