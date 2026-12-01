# Accord Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-01

### Added
- Accord, a 100 % free dating app built on the boilerplate.
- API: profiles, preferences, interests catalog, approximate location, photo
  pipeline (sanitising re-encode, signed URLs), discovery with mutual filters
  and pluggable ranking, likes/passes with race-safe matching, match-scoped
  chat with read receipts, WebSocket realtime, blocks, reports, account
  recovery codes, account deletion, rate limiting, body limits, tracked
  migrations, demo seed command.
- Mobile: new design system (light/dark), onboarding, swipe deck, match
  celebration, conversations, chat, notifications, settings, safety flows.
- Tests: HTTP integration suite (journeys, permissions, concurrency,
  realtime), Jest tests, API smoke test, Playwright web journey; CI jobs for
  API, mobile, end-to-end and Docker.

### Changed
- Access tokens are now checked against their session on every request.
- Docker image runs as a non-root user and ships the seed binary.
- Single `docker-compose.yml` at the repository root.

### Removed
- Stripe billing and subscriptions (the product is free), posts, comments,
  votes, users directory (exposed e-mails), metadata-only files module,
  Tamagui, PowerShell QA scripts and Maestro flow.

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
