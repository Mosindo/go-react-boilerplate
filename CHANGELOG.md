# Meetsme Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed
- Deleting a conversation locally now also erases its history for that user: if the peer writes again, only the
  new messages are shown (the peer keeps the full history).

## [1.0.0] - 2026-12-13

### Added
- Meetsme, a 100% free dating app: onboarding (18+ check, photos, interests, approximate location), discovery with
  swipe, mutual likes and matches, free "who liked me" list, realtime chat with read receipts, in-app notifications,
  preferences, privacy settings (pause, hide distance, delete location), block, report, unmatch, account deletion.
- Backend features `profiles`, `photos`, `discovery`, `safety`; rewritten `auth`, `chat`, `notifications`.
- Platform packages: tracked migrations, `httpx`, `apperr`, `storage`, `media` (signed URLs), `geo`, `mailer`,
  `realtime` (WebSocket hub), rate limiting.
- Password recovery by emailed code; account deletion with data and file removal.
- Image pipeline: content sniffing, size/dimension limits, EXIF/GPS stripping, orientation, resizing.
- `cmd/seed` demo data (refuses production) and `cmd/moderate` moderation tool; auto-hide after 3 distinct reports.
- Mobile design system (light/dark), React Navigation 7, ESLint, Prettier, Jest, Playwright web E2E, Maestro flow.
- CI pipeline: backend (race tests against PostgreSQL), mobile checks, end-to-end, Docker build.

### Changed
- Fresh database schema (start from an empty database).
- Single `docker-compose.yml`; non-root API image with healthcheck.

### Removed
- Stripe billing, organizations/multi-tenancy, posts, comments, votes, user directory, metadata-only files.
- Tamagui and the PowerShell QA scripts.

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
