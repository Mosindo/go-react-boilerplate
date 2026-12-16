# Meetsme Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-16

### Added
- Meetsme, a 100% free dating app built on the boilerplate.
- API features: profiles, photos (sanitised uploads, signed URLs), discovery with mutual preferences and approximate distance, likes/passes and race-free matching, match-scoped realtime chat with read receipts, blocks, reports, server-generated notifications, account recovery by email code, password change, account deletion.
- WebSocket realtime layer (tickets + PostgreSQL LISTEN/NOTIFY).
- Tracked migrations, demo seed command, rate limiting, session-checked access tokens.
- Mobile/web app: onboarding, swipe deck, profile details, matches, chat, notifications, preferences, privacy, blocked users, account screens; light/dark themes.
- Tests: Go unit + integration suite, Jest, ESLint, API smoke and Playwright web E2E; CI workflows.

### Removed
- Stripe billing, posts, comments, votes, users directory, generic file metadata, organizations (multi-tenant), Tamagui, PowerShell QA scripts, duplicate `infra/docker-compose.yml`.

### Changed
- Database schema replaced by tracked migrations; databases created by the old boilerplate must be reset.

## [0.1.0] - 2026-03-17

### Added
- Introduced a standardized documentation set with `README.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, and `docs/ARCHITECTURE.md`.
- Added a generic changelog for future platform releases.

### Changed
- Converted the repository from a single-product application into `go-react-saas`, a reusable fullstack boilerplate.
- Repositioned the repository as `go-react-saas`, a reusable fullstack boilerplate for social, forum, SaaS, marketplace, and community products.
- Updated project descriptions, examples, and documentation to use generic module language.
- Aligned the documentation with the feature-first backend and generic frontend shell.

### Removed
- Removed legacy status and daily log documents tied to earlier single-product tracking.
- Removed remaining product-specific naming from repository-level documentation.
