# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-18

### Added
- Free dating product "Lueur": profiles (18+), preferences, interests, coarse location, photos (upload,
  re-encoding without metadata, reorder, replace, delete, signed URLs).
- Discovery with mutual filters and transparent ranking behind a `Recommender` interface; like/pass swipes;
  exactly-once match creation under concurrency; unmatch.
- Match-gated chat with realtime WebSocket delivery, read receipts, unread counts and local history clearing.
- Blocking, reporting (auto-block), in-app notifications with unread count and read-all.
- Account recovery by emailed code, password change, full account deletion with data and file purge.
- Session revocation checked on every request, rate limiting, trusted proxies, tracked migrations.
- Expo client: onboarding, swipe deck, full profiles, match modal, conversations, notifications, settings,
  warm dark design system, accessibility labels, web support.
- Demo seed (`cmd/seed`), API smoke test, Playwright browser E2E, ESLint, Prettier, Jest, CI jobs.

### Removed
- Stripe billing, posts, comments, public user listing and the metadata-only files module.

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
