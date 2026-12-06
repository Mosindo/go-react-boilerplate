# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-06

### Added
- Free dating product "Lueur": onboarding, profiles, photos, discovery deck, likes/passes, mutual matches, real-time chat with read receipts, in-app notifications, preferences, profile pause, blocking, reporting, password recovery, password change and account deletion.
- Tracked database migrations with a new schema (profiles, interests, photos, swipes, matches, conversations, messages, blocks, reports, notifications, password reset tokens).
- WebSocket realtime hub, signed media URLs, image processing (resize + metadata stripping), abuse rate limits.
- Demo data seed command (flagged demo accounts, disabled in production).
- HTTP integration tests against PostgreSQL, Jest unit/component tests, API smoke test and Playwright browser E2E; ESLint and Prettier for the app.

### Changed
- Mobile app rebuilt with an original design system (dark and light themes) and French UI.
- Authentication: sessions checked on every request, refresh tokens bound to their current hash, strict e-mail normalization and password policy.
- CI runs integration tests with PostgreSQL and the race detector, then the Docker API with smoke and browser E2E tests.

### Removed
- Generic SaaS modules unrelated to the product: posts, comments, generic files, Stripe billing, organizations/multi-tenancy, user directory, Tamagui, PowerShell QA-lite scripts.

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
