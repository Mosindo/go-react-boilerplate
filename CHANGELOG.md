# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-04

### Added
- Lueur, a free dating application built on the boilerplate: onboarding, profiles, photos, discovery with mutual
  preferences, likes/passes, race-free matching, realtime chat (WebSocket), notifications, blocks, reports,
  privacy settings, password recovery and account deletion.
- Tracked SQL migrations, demo seed command, rate limiting, signed media URLs, image sanitisation.
- Light/dark themed French UI, ESLint/Prettier/Jest tooling, API and Playwright web end-to-end tests, CI jobs.

### Changed
- Every authenticated request now checks that its session is still active.
- Gin only trusts configured proxies (`TRUSTED_PROXIES`).

### Removed
- Stripe billing, organizations, posts, comments, votes, generic users/files endpoints, Tamagui, PowerShell
  smoke scripts and Maestro flow (replaced by cross-platform Node/Playwright scripts).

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
