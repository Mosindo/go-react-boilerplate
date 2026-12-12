# End-to-end tests

`critical-flow.mjs` drives the **real web build** of the Expo app with two
browser users against a running API and checks the critical flow:
register → onboarding (profile, preferences, interests, photo) → discovery →
like → mutual like → match → realtime chat both ways → read receipt →
notifications → account deletion.

```bash
# 1. Start PostgreSQL + API in development mode (see the root README), e.g.
docker compose up -d --build            # API on http://localhost:18080

# 2. Run the flow (builds apps/mobile with EXPO_PUBLIC_E2E=1 first)
cd e2e
npm install
npx playwright install chromium         # first run only
E2E_API_URL=http://localhost:18080 npm test
```

`EXPO_PUBLIC_E2E=1` only adds a hidden button on the onboarding photo step
that uploads a generated image, because browsers cannot drive the native photo
picker. Never set it for real builds.

The API must allow the test origin: add `http://localhost:4173` to
`ALLOWED_ORIGINS` (or use `E2E_WEB_PORT` with a matching origin).

Native E2E (Maestro) lives in `apps/mobile/e2e/maestro`.
