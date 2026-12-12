# Lueur mobile app

Expo (React Native + web) client of Lueur. See the root README for setup.

```text
App.tsx                  providers: safe area, React Query, session, theme
src/
├─ api/                  the only place that talks to the network
│  ├─ client.ts          fetch wrapper: base URL, bearer token, refresh-on-401 (single flight), typed ApiError {status, code}
│  ├─ types.ts           API types mirroring docs/API.md
│  ├─ queryKeys.ts       React Query keys
│  └─ auth, profile, photos, discovery, matches, safety, notifications, realtime
├─ session/              SessionProvider: restore tokens, current user, sign in/out
├─ navigation/           Auth stack → Onboarding → Main tabs (Discover, Matches, Activity, Profile) + modal/stack screens
├─ realtime/             WebSocket connection (ticket auth, backoff, AppState aware) folding events into the query cache
├─ screens/              route-level screens (auth, onboarding, discover, matches, activity, profile)
├─ features/             feature components (swipe card, photo pager/manager, profile fields, location, report sheet…)
├─ shared/ui/            design system primitives (Text, Button, Input, Chip, Toggle, Sheet, Toast, states…)
├─ theme/                light/dark tokens and useTheme()
├─ store/tokenStore.ts   SecureStore on native, memory only on web
└─ utils/                pure helpers (formatting, validation) with unit tests
```

Rules:

- UI code never calls `fetch`; it uses `src/api/*` through React Query.
- Server state lives in React Query; realtime events update the cache, polling only runs
  while the socket is disconnected.
- No secrets in the app: `EXPO_PUBLIC_*` variables are public.

Scripts: `npm run start | web | ios | android | start:phone`, `npm run typecheck`,
`npm run lint`, `npm test`, `npm run build:web`, `npm run e2e:smoke` (API smoke test),
`npm run e2e:native` (Maestro, needs a development build and a device/emulator).

`EXPO_PUBLIC_E2E=1` is reserved for the browser E2E test (`/e2e`): it adds a hidden
button that uploads a generated photo during onboarding. Never set it for real builds.
