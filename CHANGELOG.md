# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-11-28

Braise: the boilerplate becomes a complete, free dating application.

### Added
- Dating domain: profiles, preferences, photos, interests, swipes, matches, match-scoped conversations, blocks, reports, notifications (new tracked migration set).
- Discovery with mutual gender/age/distance filters and a pluggable ranking strategy.
- Race-safe mutual matching, unmatch, idempotent chat messages, read receipts, local conversation hiding.
- WebSocket realtime channel (messages, read receipts, matches, notifications).
- Photo pipeline: content sniffing, decompression-bomb guard, EXIF/GPS stripping, downscaling, signed expiring media URLs.
- Account recovery codes by e-mail, password change, account deletion with data and file removal.
- Immediate session revocation, rate limiting, trusted proxy configuration, JSON body size limit, graceful shutdown.
- Demo seed command with clearly flagged demo accounts.
- Expo app "Braise": onboarding wizard, swipe deck, match celebration, chat, activity, profile editing, preferences and privacy, safety tools, French UI, dark theme.
- ESLint, Prettier, frontend unit tests, API and Playwright web end-to-end scenarios, Docker health-checked CI.

### Changed
- Migrations are tracked (`schema_migrations`) and applied once, under an advisory lock.
- Docker image runs as a non-root user and ships the seed binary; uploads live in a volume.

### Removed
- Stripe billing, subscriptions and organizations (the app is free), posts, comments, votes, user listing, metadata-only files module, Tamagui, PowerShell QA scripts and Maestro flow.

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
