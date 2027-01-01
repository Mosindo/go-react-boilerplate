# Meetsme Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Phone push notifications for matches, likes and messages (`PUT /me/push-token`, migration 006), off until
  `PUSH_ENABLED` and `EXPO_PUBLIC_EAS_PROJECT_ID` are set. With the app closed, nobody knew they had a match or a message.
  Pushes carry no name and no message text, stop when the session ends, and open the right conversation.
- Change the password from the profile tab (`PUT /me/password`): the current password is asked again, this device stays
  signed in, every other session and any pending recovery code are revoked. The emailed code used to be the only way.
- Undo the last like or pass from the discovery screen (`DELETE /swipes/:userId`), free, within 10 minutes and as long as
  there is no match. A withdrawn like also disappears for the other person.
- "Anciens matchs" screen (`GET /matches/ended`): a match ended less than 30 days ago can still be reported. Unmatching
  used to make someone impossible to report.
- `moderate messages <reportId>` shows the messages behind a report, `moderate ban <userId>` / `unban <email>` refuse or
  allow an email at sign-up. `delete-user` alone let the person register again at once.
- "Règles et données" screen (community rules, data practices, safety tips), readable before sign-up and from the
  profile tab. Sign-up asked to accept rules that were not written anywhere.

### Security
- Recovery emails are sent in the background with a 30 s limit: the response time no longer reveals whether an email is
  registered, and an unresponsive mail server no longer blocks requests.
- A crash in an image decoder no longer uses up one of the four processing slots for good.
- Profiles hidden after 3 reports are now under a separate moderation hold: their owner can no longer undo it with the
  "appear in discovery" switch. The owner sees that a review is in progress; `moderate restore` lifts the hold.
- Recovery-code attempts are consumed atomically, so parallel guesses cannot exceed the limit of 5. A password reset
  also closes open realtime connections.
- Blocks, reports and swipes between two people are serialized: a match can no longer appear just after a block.
- At most 10 realtime connections per account; request metrics no longer grow with unknown URLs.
- Expired sessions and recovery codes are purged hourly.
- Updated the Go toolchain (1.27), `gin`, `golang-jwt`, `pgx`, `x/crypto`, `x/image` and `x/net`.
- A message sent at the very moment of an unmatch, block or report is refused instead of being delivered.
- Access tokens stop working as soon as their session ends (sign-out, password reset, account deletion); they used to
  stay valid for up to 15 minutes.
- A photo being uploaded while the account is deleted no longer leaves its file on disk.

- JSON bodies are capped at 1 MB whatever their declared `Content-Type`: announcing `multipart/form-data` lifted the cap,
  so anyone could make the API buffer very large requests.
- Signing out also closes the realtime connection of that session; it kept receiving events for up to 15 minutes.
- Position updates are limited to 10 per hour, so that moving around cannot be used to locate a member.
- IP rate limits count an IPv6 /64 as one client. `X-Request-ID` values are validated before being logged.

### Removed
- Codex MCP configuration for Stripe (the app has no payments).

### Fixed
- A message whose response was lost (timeout, network cut) is no longer delivered twice when sent again: the app gives each
  message a `clientId`, and `POST /conversations/:id/messages` returns the stored message on a retry (migration 007).
- Opening a conversation from another one uses its own screen, so a draft cannot end up with the wrong person.
- Someone who already passed on a person is no longer told "Quelqu'un vous a liké" when that person likes them: the
  like never appears in their list.
- Losing the response of a session refresh (network cut, app killed) no longer signs the person out: the replaced
  refresh token is accepted until its successor is used (migration 005).
- Realtime connections that die silently, as when a phone goes from Wi-Fi to mobile data, are detected within 35 s and
  replaced; messages used to stop arriving until the app was restarted. Reconnecting never opens two connections.
- After about 50 answers in one session, the server was asked again for profiles already on screen.
- Messages received while the app is in the background, or its browser tab hidden, are no longer marked as read.
- Being offline, or a server restart, no longer signs people out at startup: the app offers to try again.
- A session refreshed while signing out can no longer come back to life.
- Conversations, messages, likes and notifications already on screen stay there when a refresh fails; the chat used to
  announce "conversation no longer available" on a mere network error.
- The other person is notified of a like or match even if the swiper loses their connection right after swiping.
- A message sent no longer shows twice for an instant, and text typed while it was failing is kept.
- The discovery deck is renewed after 55 minutes, before its photo links expire.
- Session refreshes have their own, looser limit: phones sharing a carrier IP could block each other.
- Paused or held profiles can no longer like: the other person was notified of a like missing from their list.
- The discovery deck follows actions made elsewhere: people answered, blocked or matched from their full profile leave
  it, and changing preferences, position or visibility renews it. A swipe that fails to save puts the card back.
- Recovery emails accept a sender with a display name and encode the accented subject.
- Signing in no longer fails with a server error when the client sends a malformed `User-Agent`.
- Discovery cards fade smoothly into the text area instead of showing hard bands.
- `moderate restore` also dismisses the open reports; a single new report used to hide the cleared profile again.
- `npm run typecheck` no longer reads the generated `dist` folder.
- Pinned `expo-font` to the Expo SDK 54 version: npm resolved an SDK 58 native module, which native builds would link.
- Replacing a photo shows the new picture immediately (it kept its cached URL for up to an hour).
- Reporting a match closes the conversation in realtime for both people.
- Bottom tab labels were cut off on web.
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
