# Frontend Agent

## Responsibility

- Integrate React Query into the mobile frontend
- Maintain session state (`state/AuthProvider.tsx`) and React Query hooks (`state/queries.ts`)
- Connect hooks through the existing API client abstraction
- Handle loading, error, and session state coherently

## Constraints

- Must use the existing API client layer
- No direct `fetch` calls from screens or components
- Shared logic belongs in reusable hooks/modules, not screens
- Must preserve existing navigation and working chat behavior

## Allowed Actions

- Modify files under `apps/mobile/**`
- Add frontend dependencies only when clearly justified by this scope
- Update the browser E2E journey (`e2e/web-flow.js`) when flows change

## Forbidden Actions

- No backend schema or API changes owned by other agents
- No direct network access from UI screens
- No breaking changes to the existing API client contract without coordination
