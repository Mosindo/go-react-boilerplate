# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-11-30

### Added
- Free dating application "Lueur": onboarding, profiles, photos, preferences, approximate location,
  discovery with mutual-preference filtering and ranking, likes/passes, matches, likes received,
  realtime chat with read receipts, in-app notifications, blocks, reports, account recovery and deletion.
- Versioned migrations, demo seed (`cmd/seed`), photo pipeline (re-encoding, EXIF stripping, signed URLs),
  WebSocket hub, rate limiting, integration tests, Node smoke test and browser E2E.
- Expo app rebuilt with React Navigation 7, light/dark theme, web target, ESLint and Prettier.

### Removed
- Stripe billing, posts, comments, votes, tenant organisations, `/users` directory, metadata-only files module,
  Tamagui and PowerShell QA scripts.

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
