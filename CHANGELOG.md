# Meetsme Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-15

### Added
- Meetsme, a free dating app built on the boilerplate: accounts with recovery and deletion,
  onboarding, photos, discovery with swipe, mutual matching, realtime chat with read receipts,
  notifications, preferences, privacy controls, blocking and reporting.
- Tracked SQL migrations, demo seed command, rate limiting, signed media URLs, image sanitizing.
- Backend integration suite on PostgreSQL, front unit tests, Playwright web E2E, ESLint/Prettier.

### Removed
- Generic posts, comments, file metadata, organizations and Stripe billing modules
  (the product is free), Tamagui (unused), Windows-only QA scripts and Maestro flow.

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
