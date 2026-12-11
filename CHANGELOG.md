# Changelog

## 2.0.0 — Lueur

The generic `go-react-saas` boilerplate becomes **Lueur**, a complete and entirely free dating app.

### Added
- Dating domain: profiles, preferences, interests, photos, discovery, swipes, matches, match-scoped chat, blocks, reports, notifications.
- Realtime WebSocket gateway and client with cache synchronisation.
- Password recovery by emailed code, password change, account deletion with full data erasure.
- Photo pipeline (sniffing, decompression-bomb guards, resize, metadata stripping) with signed media URLs.
- Tracked migrations (`schema_migrations`), rate limiting, trusted proxies, request body limits, immediate session revocation.
- Demo seed command, ESLint, Node unit tests, Go integration tests, API smoke test and Playwright UI end-to-end test; CI running all of them plus a Docker health check.
- New mobile app: French UI, dark warm identity, onboarding, swipe deck, chat, settings.

### Removed
- Stripe billing, posts, comments, votes, organizations, the `/users` directory, metadata-only files module.
- Tamagui, Maestro flows and PowerShell QA scripts; duplicate `infra/` compose file.

### Migration note
Databases created by the previous boilerplate are detected and rejected at startup: reset them (`docker compose down -v`).
