# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-12

The boilerplate becomes **Lueur**, a free dating app.

### Added
- API: profiles, preferences, privacy, approximate location, interests; secure photo pipeline
  with signed URLs; discovery with mutual eligibility and pluggable ranking; likes, passes and
  race-safe matches; chat with read receipts, pagination, hide and unmatch; blocks and reports;
  server-side notifications; WebSocket realtime over PostgreSQL LISTEN/NOTIFY; password reset;
  account deletion; abuse rate limiting; tracked migrations; demo seed (development only).
- App: onboarding, swipe deck, profile detail, match celebration, matches and realtime
  conversations, activity feed, profile editing with photo manager, preferences,
  privacy & safety, account deletion, light/dark theme.
- Tests: Go unit and integration tests (HTTP + WebSocket), app unit tests, ESLint,
  API smoke test, browser E2E of the critical flow; CI runs them all.

### Removed
- Stripe billing, organizations/multi-tenancy, posts, comments, votes, public user directory,
  metadata-only files module, Tamagui, PowerShell QA scripts and the duplicate `infra/` Compose file.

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
