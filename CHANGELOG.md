# Meetsme Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-20

### Added
- Meetsme dating product: onboarding, profiles, photos, preferences, coarse geolocation, discovery with
  swipes, mutual matching, free "likes received", realtime chat with read receipts, notifications,
  blocking, reporting with automatic review threshold, account deletion and password recovery.
- WebSocket realtime hub, signed media URLs, image normalisation (EXIF stripping), rate limiting.
- Tracked SQL migrations, demo seed command (`cmd/seed`), HTTP integration test suite, web E2E flow.

### Removed
- Stripe billing, organizations/tenancy, posts, comments, votes and the generic files/users modules.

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
