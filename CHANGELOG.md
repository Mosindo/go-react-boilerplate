# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-07

Lueur: the boilerplate becomes a complete, 100% free dating application.

### Added
- Profiles, preferences, privacy settings, coarse location and interests.
- Photo pipeline (type sniffing, decompression-bomb guard, EXIF-stripping re-encode, resize), ordering, replacement and signed private URLs.
- Discovery with mutual gender/age/distance filters and ranking; swipes; race-free reciprocal matching; unmatch.
- Match-gated chat with cursor pagination, read receipts, local deletion and realtime WebSocket delivery.
- In-app notifications for matches and messages with preferences.
- Blocking and reporting (reports auto-block).
- Account recovery by e-mailed code, password change, account deletion with file cleanup.
- Rate limiting, trusted proxies, graceful shutdown, tracked migrations, demo seed command.
- New Expo app: onboarding, swipe deck, match screen, chat, activity, profile and settings, light/dark theme.
- Tests: Go unit and HTTP/PostgreSQL integration tests, Jest unit tests, API and Playwright web end-to-end tests, Maestro native flow; CI rewritten.

### Removed
- Stripe billing, posts, comments, votes, generic files metadata and the user directory endpoint (contrary to the free product or to member privacy).
- Tamagui (unused), PowerShell QA scripts, duplicated `infra/` compose file.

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
