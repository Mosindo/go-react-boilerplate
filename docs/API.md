# Meetsme API contract

REST + JSON over HTTP, one WebSocket endpoint for realtime events.
All timestamps are RFC 3339 UTC strings. All IDs are UUID strings.

## Conventions

- Authenticated endpoints require `Authorization: Bearer <accessToken>`.
- Access tokens are HS256 JWTs valid 15 minutes. Refresh tokens are opaque, rotated on every refresh, valid 30 days.
- Error responses always have the shape:

```json
{ "error": "Human readable message", "code": "machine_code", "fields": { "firstName": "required" } }
```

`fields` is only present for validation errors (`code = "validation_failed"`, HTTP 400).

Common codes: `validation_failed` (400), `unauthorized` (401), `forbidden` (403), `not_found` (404),
`conflict` (409), `payload_too_large` (413), `unsupported_media_type` (415), `rate_limited` (429), `internal` (500).

- List endpoints accept `limit` (bounded server-side) and return `nextCursor` (string or `null`).
  Pass it back as `cursor` to load the next page.

## Shared objects

```ts
type Gender = "woman" | "man" | "nonbinary";
type RelationshipGoal = "long_term" | "short_term" | "friendship" | "undecided";

type Interest = { id: number; slug: string; label: string };

type Photo = { id: string; url: string; position: number; width: number; height: number };
// url is an absolute, signed, time-limited URL. Position 0 is the main photo.

type OwnProfile = {
  userId: string;
  firstName: string;
  birthdate: string;          // YYYY-MM-DD
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  interests: Interest[];
  photos: Photo[];
  hasLocation: boolean;
  isVisible: boolean;         // false = paused, hidden from discovery
  isComplete: boolean;        // profile + at least one photo
  updatedAt: string;
};

type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  jobTitle: string;
  heightCm: number | null;
  relationshipGoal: RelationshipGoal | null;
  interests: Interest[];
  photos: Photo[];
  distanceKm: number | null;  // rounded, never below 1; null when unknown
  likedYou: boolean;
};

type Preferences = {
  interestedIn: Gender[];     // at least one
  minAge: number;             // 18..99
  maxAge: number;             // minAge..99
  maxDistanceKm: number;      // 1..500
};

type UserSummary = { userId: string; firstName: string; age: number; photoUrl: string | null };

type Message = {
  id: string;
  conversationId: string;
  senderId: string;
  body: string;
  createdAt: string;
};

type ConversationSummary = {
  id: string;
  matchId: string;
  matchedAt: string;
  user: UserSummary;
  lastMessage: Message | null;
  unreadCount: number;
};

type Notification = {
  id: string;
  type: "match" | "like" | "message";
  title: string;
  body: string;
  data: Record<string, string>;   // e.g. { conversationId } or { userId }
  isRead: boolean;
  createdAt: string;
};
```

## Health

- `GET /health` → `200 {"status":"ok"}` or `503`.

## Auth

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/auth/register` | `{email, password, acceptTerms: true}` | `201 AuthResponse` |
| POST | `/auth/login` | `{email, password}` | `200 AuthResponse` |
| POST | `/auth/refresh` | `{refreshToken}` | `200 AuthResponse` |
| POST | `/auth/logout` | `{refreshToken}` | `204` |
| POST | `/auth/password/forgot` | `{email}` | `202` (always, no account enumeration) |
| POST | `/auth/password/reset` | `{email, code, newPassword}` | `204` (revokes every session) |

```ts
type Me = {
  id: string;
  email: string;
  createdAt: string;
  hasProfile: boolean;
  photoCount: number;
  profileComplete: boolean;
};
type AuthResponse = { accessToken: string; refreshToken: string; user: Me };
```

Password rules: 8–128 characters, at least one letter and one digit.
The reset code is 6 digits, valid 15 minutes, 5 attempts max. It is sent by email (SMTP) or, in development
without SMTP, written to the API log.

## Account

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/me` | – | `200 Me` |
| PUT | `/me/password` | `{currentPassword, newPassword}` | `204` (revokes other sessions) |
| DELETE | `/me` | `{password}` | `204` – deletes the account, profile, photos (files included), likes, matches, messages, notifications |
| GET | `/me/badges` | – | `200 {unreadMessages, unreadNotifications, likesReceived}` |

## Profile

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/profile` | – | `200 OwnProfile` or `404 not_found` when not created yet |
| PUT | `/profile` | `ProfileInput` | `200 OwnProfile` (create or update) |
| PUT | `/profile/location` | `{latitude, longitude}` | `204` |
| DELETE | `/profile/location` | – | `204` |
| PUT | `/profile/visibility` | `{isVisible}` | `200 OwnProfile` |
| GET | `/interests` | – | `200 {interests: Interest[]}` |
| GET | `/preferences` | – | `200 Preferences` (defaults if never saved) |
| PUT | `/preferences` | `Preferences` | `200 Preferences` |

```ts
type ProfileInput = {
  firstName: string;          // 1..40 chars, letters/spaces/-/'
  birthdate: string;          // YYYY-MM-DD, user must be 18..99
  gender: Gender;
  bio?: string;               // 0..500 chars
  city?: string;              // 0..80 chars
  jobTitle?: string;          // 0..80 chars
  heightCm?: number | null;   // 120..230
  relationshipGoal?: RelationshipGoal | null;
  interestIds?: number[];     // 0..10 known ids
};
```

Location privacy: coordinates are rounded server-side to 2 decimals (~1 km) before storage and are never
returned by the API. Other users only see `distanceKm`, rounded to the kilometre (minimum 1).

## Photos

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/profile/photos` | multipart, field `photo` | `201 Photo` |
| PUT | `/profile/photos/{photoId}` | multipart, field `photo` | `200 Photo` (replace, keeps position) |
| DELETE | `/profile/photos/{photoId}` | – | `204` |
| PUT | `/profile/photos/order` | `{photoIds: string[]}` (all ids, new order) | `200 {photos: Photo[]}` |
| GET | `/media/{key}?exp=..&sig=..` | – | image bytes (signed URL, no bearer needed) |

Constraints: JPEG or PNG (sniffed from content, not from the file name), ≤ 8 MB, ≤ 40 megapixels, 6 photos max.
Every upload is decoded and re-encoded as JPEG (max 1600 px side) so EXIF metadata such as GPS is stripped.

## Discovery & matching

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/discovery?limit=10` | – | `200 {profiles: PublicProfile[]}` |
| GET | `/profiles/{userId}` | – | `200 PublicProfile` |
| POST | `/swipes` | `{targetUserId, action: "like" \| "pass"}` | `200 {matched: boolean, conversation: ConversationSummary \| null}` |
| GET | `/likes/received?limit=20&cursor=` | – | `200 {profiles: PublicProfile[], nextCursor}` |

Rules enforced server-side: the caller must have a complete profile, cannot swipe themselves, cannot swipe
twice on the same person (`409 conflict`), cannot swipe blocked users or hidden profiles (`404`).
Mutual likes create exactly one match + conversation (pair is locked inside the transaction).
Discovery never returns profiles already swiped, blocked in either direction, paused, incomplete, or outside
the mutual gender / age / distance preferences.

## Conversations

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/conversations?limit=20&cursor=` | – | `200 {conversations: ConversationSummary[], nextCursor}` |
| GET | `/conversations/{id}/messages?limit=30&cursor=` | – | `200 {messages: Message[], otherLastReadAt: string \| null, nextCursor}` (newest first) |
| POST | `/conversations/{id}/messages` | `{body}` (1..2000 chars) | `201 Message` |
| POST | `/conversations/{id}/read` | – | `204` |
| DELETE | `/conversations/{id}` | – | `204` hides the conversation for the caller only (it reappears on a new message) |
| DELETE | `/matches/{matchId}` | – | `204` unmatch: deletes the conversation for both users |

Only the two participants of a conversation can read or write it (`404` for anyone else).

## Safety

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/blocks` | `{userId}` | `204` (also removes any match/conversation) |
| GET | `/blocks` | – | `200 {blocks: [{userId, firstName, blockedAt}]}` |
| DELETE | `/blocks/{userId}` | – | `204` |
| POST | `/reports` | `{userId, reason, details?}` | `201 {id}` (also blocks the user) |

`reason` ∈ `fake_profile | inappropriate_content | harassment | spam | underage | other`, `details` ≤ 1000 chars.
A profile reported by 3 distinct users is hidden from discovery pending review.

## Notifications

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/notifications?limit=20&cursor=` | – | `200 {notifications: Notification[], unreadCount, nextCursor}` |
| POST | `/notifications/{id}/read` | – | `204` |
| POST | `/notifications/read-all` | – | `204` |

## Realtime – `GET /ws` (WebSocket)

1. Connect to `ws(s)://<api>/ws`.
2. Within 10 s send `{"type":"auth","token":"<accessToken>"}`. The server answers `{"type":"ready"}` or closes
   the socket with code 4401.
3. Server → client events (`{"type": string, "data": object}`):
   - `message.created` – `Message`
   - `conversation.read` – `{conversationId, userId, readAt}`
   - `conversation.removed` – `{conversationId}` (unmatch or block)
   - `match.created` – `ConversationSummary` (from the receiver's point of view)
   - `notification.created` – `Notification`
4. The server pings every 30 s; clients should reconnect with backoff and refetch lists after reconnecting.

## Rate limits (per IP for auth, per user otherwise)

| Scope | Limit |
| --- | --- |
| register / login / password / account endpoints | 20 / minute (`AUTH_RATE_LIMIT_PER_MINUTE`) |
| swipes | 120 / minute |
| messages | 60 / minute |
| photo uploads | 20 / minute |
| reports | 10 / hour |

Exceeding a limit returns `429 rate_limited` with a `Retry-After` header.
