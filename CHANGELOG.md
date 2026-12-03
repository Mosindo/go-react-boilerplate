# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-03

### Added
- Lueur, a free dating application built on the former `go-react-saas` boilerplate.
- API: profiles, preferences, interests, rounded location and privacy settings; photo upload/replace/delete/reorder with
  server-side validation, EXIF stripping and signed media URLs; discovery feed with mutual filters and ranking v1;
  like/pass with race-safe mutual matching; "who liked me" for everyone; real-time chat over WebSocket with read
  receipts and unread counts; blocks and reports; in-app notifications; password recovery codes; account deletion
  with full data erasure; per-route rate limiting; versioned migrations; demo data seed command.
- App: new "Lueur" identity (light and dark), onboarding, swipe deck, full profile view, match celebration, likes,
  conversations and chat, notifications, profile/photos/preferences/privacy/blocked settings, report/block flow,
  account deletion.
- Tests: Go unit and integration suites against PostgreSQL, app unit tests, Playwright end-to-end journey on the web
  build, API smoke script, single CI workflow.

### Removed
- Stripe billing, subscriptions and organizations (incompatible with a free product), posts, comments, generic file
  metadata API, user directory (exposed e-mails), Tamagui, PowerShell QA scripts and Maestro flow of the boilerplate.

### Changed
- JWT access tokens are bound to server sessions (immediate revocation), only HS256 with mandatory expiration and issuer.
- `X-Forwarded-For` is trusted only from configured proxies.

### Security (post-review hardening)
- Refresh-token reuse revokes the session; WebSockets close on logout and token expiry.
- Passwords limited to 72 bytes (bcrypt), atomic reset-code attempt budget, wrong password on account deletion returns 403.
- Likes require the target to be discoverable (or to have liked you); search radius applies both ways; coarser
  distance buckets and rate-limited location updates.

## [0.1.0] - 2026-03-17

### Added
- Generic `go-react-saas` boilerplate (Go API, Expo app, Docker Compose).
