# Frontend Agent

## Responsibility

- Maintain the Expo client (screens, features, UI kit, theme)
- Keep server state in React Query and session state in `AuthProvider`
- Connect everything through the `src/api` client abstraction
- Handle loading, error, and session state coherently

## Constraints

- Must use the existing API client layer
- No direct `fetch` calls from screens or components
- Shared logic belongs in reusable hooks/modules, not screens
- Must preserve existing navigation, realtime and chat behavior

## Allowed Actions

- Modify files under `apps/mobile/**`
- Add frontend dependencies only when clearly justified by this scope
- Update the end-to-end scripts (`apps/mobile/e2e`) when critical flows change

## Forbidden Actions

- No backend schema or API changes owned by other agents
- No direct network access from UI screens
- No breaking changes to the existing API client contract without coordination
