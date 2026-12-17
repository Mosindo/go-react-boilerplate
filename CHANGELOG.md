# Lueur Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-12-17

### Added
- Free dating application "Lueur": accounts, onboarding, profiles, photos, discovery, likes, matches, realtime chat, notifications, privacy settings, blocking, reporting and account deletion.
- API features `profiles`, `photos`, `discovery`, `matches`, `chat`, `moderation`, `notifications`, `realtime`; password reset and change.
- Tracked SQL migrations, demo seed command, integration tests, API smoke test, browser E2E test.

### Changed
- Mobile app rebuilt with a new light/dark design system and React Navigation stacks.
- Auth tokens no longer carry organizations; access tokens are checked against active sessions.

### Removed
- Stripe billing, organizations/tenancy, posts, comments, votes, public user listing, file metadata module, Tamagui, PowerShell QA scripts and Maestro flow for the former UI.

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
