# Lueur API reference

Base URL: `http://localhost:18080` in local development. JSON everywhere except photo upload (multipart) and photo
download (JPEG). Authenticated endpoints require `Authorization: Bearer <accessToken>`.

Errors always use `{"error": "<message>"}` with a meaningful status: `400` validation, `401` missing/expired
session, `403` forbidden (e.g. chat without match, incomplete profile), `404` not found or not visible, `409`
conflict (duplicate email, already answered profile, photo limit), `413` upload too large, `429` rate limited
(`Retry-After` header), `5xx` server error.

## Health

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/health` | `200 {"status":"ok"}` or `503` when the database is unreachable |

## Auth & account

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/auth/register` | `{email, password}` | `201 {accessToken, refreshToken, user}` |
| POST | `/auth/login` | `{email, password}` | `200 {accessToken, refreshToken, user}` |
| POST | `/auth/refresh` | `{refreshToken}` | `200` new token pair (rotation) |
| POST | `/auth/logout` | `{refreshToken}` | `204` |
| POST | `/auth/password/forgot` | `{email}` | `202` (same answer for unknown emails) |
| POST | `/auth/password/reset` | `{email, code, newPassword}` | `204`, revokes all sessions |
| GET | `/me` 🔒 | — | `{id, email, organizationId, createdAt}` |
| POST | `/me/password` 🔒 | `{currentPassword, newPassword}` | `204`, revokes other sessions |
| DELETE | `/me` 🔒 | `{password}` | `204`, deletes the account and its data |

Password policy: 8–128 characters with at least one letter and one digit.

## Profile

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/interests` 🔒 | — | `{interests: [{id, slug, label, category}]}` |
| GET | `/me/profile` 🔒 | — | `MyProfile` or `404` before onboarding |
| PUT | `/me/profile` 🔒 | `{firstName, birthdate: "YYYY-MM-DD", gender, bio, jobTitle, city, interestIds}` | `MyProfile` |
| PUT | `/me/preferences` 🔒 | `{interestedIn: Gender[], minAge, maxAge, maxDistanceKm}` | `MyProfile` |
| PUT | `/me/privacy` 🔒 | `{isVisible, showDistance}` | `MyProfile` |
| PUT | `/me/location` 🔒 | `{latitude, longitude, city?}` | `MyProfile` (coordinates rounded to ~1 km, never returned) |
| DELETE | `/me/location` 🔒 | — | `MyProfile` |
| GET | `/profiles/:userId` 🔒 | — | `ProfileCard` if visible (or matched) and not blocked, else `404` |

`Gender` is `woman`, `man` or `nonbinary`. Age must be ≥ 18. Up to 10 interests.

`MyProfile`: `userId, firstName, birthdate, age, gender, bio, jobTitle, city, hasLocation, isVisible, showDistance,
interests[], photos[{id,url,position}], preferences, isComplete, updatedAt`.

`ProfileCard` (what other members see): `userId, firstName, age, gender, bio, jobTitle, city, distanceKm (rounded or
null), interests[], photos[], isDemo`.

## Photos

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/me/photos` 🔒 | — | `{photos: [...]}` |
| POST | `/me/photos` 🔒 | multipart field `photo` (JPEG/PNG/WebP, ≤ 10 MB, ≥ 200×200) | `201 Photo` (`409` after 6) |
| PUT | `/me/photos/:photoId` 🔒 | multipart field `photo` | `200 Photo` (same position) |
| PUT | `/me/photos/order` 🔒 | `{photoIds: [...]}` (exact permutation) | `{photos}` — first is primary |
| DELETE | `/me/photos/:photoId` 🔒 | — | `{photos}` (positions compacted) |
| GET | `/photos/:photoId?exp=&sig=` | — | JPEG; signed URL returned by the API, expires |

## Discovery & matching

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/discovery?limit=10` 🔒 | — | `{profiles: ProfileCard[]}` (`403` until the profile has a photo) |
| POST | `/swipes` 🔒 | `{targetUserId, action: "like" \| "pass"}` | `201 {action, matched, match?: {id, user: ProfileCard, createdAt}}`; `409` if already answered, `404` if unavailable |
| DELETE | `/matches/:userId` 🔒 | — | `204`, ends the match and deletes the conversation |

## Chat (requires an active match)

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/chats?limit=&offset=` 🔒 | — | `{chats: [{matchId, user: {userId, firstName, photoUrl}, matchedAt, lastMessage, unreadCount}], totalUnread}` |
| GET | `/chats/:userId/messages?limit=50&before=<RFC3339>` 🔒 | — | `{messages (oldest first), hasMore, otherLastReadAt}` |
| POST | `/chats/:userId/messages` 🔒 | `{content}` (1–2000 chars) | `201 Message` |
| POST | `/chats/:userId/read` 🔒 | — | `{readAt}` |
| DELETE | `/chats/:userId/messages` 🔒 | — | `204`, hides history for the caller only |

## Safety

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/blocks` 🔒 | — | `{blocks: [{userId, firstName, blockedAt}]}` |
| POST | `/blocks` 🔒 | `{userId}` | `204`, also ends any match |
| DELETE | `/blocks/:userId` 🔒 | — | `204` |
| POST | `/reports` 🔒 | `{userId, reason, details?}` | `201 {id, status, createdAt}`, also blocks |

Report reasons: `fake_profile`, `inappropriate_content`, `harassment`, `spam`, `underage`, `other`.

## Notifications

| Method | Path | Response |
| --- | --- | --- |
| GET | `/notifications?limit=&cursor=` 🔒 | `{notifications: [{id, type, title, body, data, isRead, createdAt, readAt}], unreadCount, nextCursor}` |
| GET | `/notifications/unread-count` 🔒 | `{unreadCount}` |
| POST | `/notifications/:id/read` 🔒 | `Notification` |
| POST | `/notifications/read-all` 🔒 | `204` |

## Realtime

1. `POST /realtime/ticket` 🔒 → `201 {ticket, expiresInSeconds: 30}`
2. Open `ws(s)://<host>/realtime?ticket=<ticket>` (single use).

Server frames (`{type, data}`): `ready`, `message.created {userId, message}`, `message.read {userId, readAt}`,
`match.created {id, user, createdAt}`, `match.ended {userId}`, `notification.created Notification`.
`userId` is always the other member of the conversation.

## Rate limits (per instance)

| Scope | Limit |
| --- | --- |
| register, login, password forgot/reset/change, account deletion | 20 / 10 min per IP |
| swipes | 120 / min per user |
| messages | 40 / min per user |
| photo uploads/replacements | 30 / hour per user |
| reports | 20 / hour per user |
| realtime tickets | 30 / min per user |
