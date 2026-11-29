# Hearth Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-11-29

### Added
- Hearth, a 100% free dating application built on the boilerplate.
- API features: profiles, preferences, coarse location, privacy settings, interests catalog, photo management
  with server-side re-encoding and signed URLs, discovery with a pluggable ranker, likes/passes, race-free
  matches, free "likes received", unmatch, match-gated chat with read receipts and cursor pagination, blocks,
  reports, in-app notifications, WebSocket realtime events, account recovery codes and account deletion.
- Platform: tracked migrations under an advisory lock, rate limiting, body limits, trusted proxies, consistent
  error envelope, storage/media/mailer/realtime packages, graceful shutdown, demo seed command.
- Mobile: complete French UI with light/dark design system, onboarding, swipe discovery, chat, settings,
  transparent token refresh and realtime client.
- Tests: Go unit and HTTP/WebSocket integration tests, Jest unit/component tests, API and browser end-to-end tests,
  Maestro device flow; CI runs all of them.

### Removed
- Stripe billing and subscriptions (incompatible with a free product), posts, comments, votes, metadata-only
  files and the email-exposing `/users` endpoints; unused Tamagui dependency; duplicated `infra/` compose file.

### Security
- Strict JWT parsing shared by HTTP and WebSocket, no trust in arbitrary `X-Forwarded-For`, EXIF/GPS stripping,
  location rounding, 18+ enforcement in service and database.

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
