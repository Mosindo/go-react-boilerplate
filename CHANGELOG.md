# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-02

### Added
- Lueur, a free dating app built on the boilerplate: accounts with password reset and deletion, 5-step onboarding, profiles, preferences, interests, photo management, approximate location, discovery with swipe deck, likes received, mutual matching, real-time chat with read receipts, blocking, reporting, notifications and badges.
- Tracked SQL migrations, rate limiting, signed media URLs, WebSocket realtime hub, demo seed command.
- API integration test suite against PostgreSQL, frontend unit tests, Playwright browser E2E, ESLint and Prettier, extended CI (API, app, E2E, Docker).

### Changed
- Rebuilt the database schema for the dating domain (reset required from the boilerplate schema).
- Redesigned the mobile app with an original light/dark visual identity.

### Removed
- Stripe billing, organizations/multi-tenancy, posts, comments, votes, the user directory and the metadata-only files module.
- Unused Tamagui dependency, PowerShell QA scripts and Maestro flow.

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
