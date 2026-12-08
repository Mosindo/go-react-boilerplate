# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-08

### Added
- Lueur, a free dating app built on the boilerplate: profiles with photos, interests, preferences and coarse location; discovery with mutual filters and ranking; likes/passes and race-safe matching; realtime chat with read receipts; in-app notifications; blocks, reports, privacy settings; password recovery and change; account deletion.
- Tracked migrations, signed media URLs, image re-encoding (metadata stripped), rate limiting, session checks on every request.
- Expo client (iOS, Android, web) with light/dark design system, onboarding, swipe deck, chat and settings.
- Demo seed command, QA script, Go integration tests, Jest tests, API smoke test, Playwright web E2E, unified CI.

### Removed
- Billing (Stripe), multi-tenant organizations, posts/comments/votes, public user directory, PowerShell QA scripts, duplicate `infra/` compose file.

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
