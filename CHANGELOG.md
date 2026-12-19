# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-19

### Added
- Free dating application built on the boilerplate: onboarding, profiles, photos, preferences, privacy settings,
  approximate location, discovery with swipe cards, mutual matching, realtime chat with read receipts,
  notifications and badges, blocking, reporting, password recovery, account deletion.
- API features `profiles`, `photos`, `discovery`, `matches`, `safety`; platform packages `httpx`, `authtoken`,
  `media`, `storage`, `imaging`, `mailer`, `realtime`; demo seed command.
- Versioned migrations (`schema_migrations`) with a new dating schema.
- Integration test suite against PostgreSQL, mobile unit/component tests, API smoke and browser E2E scripts.
- ESLint, Prettier and Jest in the mobile app; CI running Postgres-backed tests, lint, format and builds.

### Changed
- Access tokens are checked against an active session on every request (immediate logout/revocation).
- Mobile app rebuilt with a themed design system (light/dark), React Navigation 7.

### Removed
- Stripe billing, organizations/multi-tenancy, posts, comments, votes, the `/users` directory and the generic
  files/chat modules; Tamagui; PowerShell QA scripts; duplicate `infra/docker-compose.yml`.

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
