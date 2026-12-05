# Braise Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-05

### Added
- Braise, a 100% free dating app built on the boilerplate: accounts, 5-step onboarding, photos, discovery with swipe, mutual-like matching, realtime chat with read receipts, notifications, preferences, privacy settings, blocking, reporting, password recovery and account deletion.
- API features `profiles`, `photos`, `discovery`, `matching`, `safety`, `realtime`; platform packages `httpx`, `storage`, `imaging`, `geo`, `mailer`, `realtime`.
- Versioned migrations tracked in `schema_migrations`.
- Per-request session check, rate limiting, trusted proxies, graceful shutdown.
- Demo seed (`cmd/seed`), API smoke test, Playwright browser E2E, Maestro native flow, ESLint, Prettier, Jest.
- CI running Go integration tests on PostgreSQL, mobile quality checks, E2E and Docker image verification.

### Changed
- Chat is scoped to matches (conversation per match) instead of open direct messages.
- Notifications are created by the server only.
- Docker image runs as a non-root user and ships the seed binary.

### Removed
- Multi-tenant organizations, Stripe billing, posts, comments, votes, generic files metadata and the public user directory.
- Tamagui (unused), PowerShell QA scripts, duplicated `infra/` compose file, Stripe MCP config.

## [0.1.0] - 2026-03-17

### Added
- Standardized documentation set and generic boilerplate positioning (`go-react-saas`).
