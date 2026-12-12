# Lueur API reference

All endpoints are JSON over HTTP unless stated otherwise. Authenticated endpoints
require `Authorization: Bearer <accessToken>`.

## Conventions

- Error body: `{"error": "<human readable message>", "code": "<snake_case_code>"}`.
- Common codes: `invalid_request` (400), `unauthorized` (401), `forbidden` (403),
  `not_found` (404), `conflict` (409), `rate_limited` (429), `internal_error` (500).
- Timestamps are RFC 3339 strings (UTC). Dates (`birthdate`) are `YYYY-MM-DD`.
- IDs are UUID strings, except interest IDs which are integers.
- List endpoints are paginated (`limit` + `offset`, or keyset cursors where noted).
- Photo `url` values are **relative signed paths** (`/media/photos/<id>?exp=…&sig=…`).
  Clients prefix them with the API base URL. Signed URLs expire (about 1–2 hours) and
  are re-issued on every profile fetch.

## Shared types

```ts
type Gender = "woman" | "man" | "nonbinary";

type Me = { id: string; email: string; createdAt: string; profileCompleted: boolean };

type AuthResponse = { accessToken: string; refreshToken: string; user: Me };

type Interest = { id: number; slug: string; label: string };

type Photo = { id: string; url: string; position: number; width: number; height: number };

type Preferences = { interestedIn: Gender[]; minAge: number; maxAge: number; maxDistanceKm: number };

type Privacy = { isVisible: boolean; showDistance: boolean };

type MyProfile = {
  userId: string;
  firstName: string;
  birthdate: string;        // YYYY-MM-DD
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  hasLocation: boolean;     // exact coordinates are never returned
  interests: Interest[];
  photos: Photo[];          // ordered by position, position 0 = main photo
  preferences: Preferences;
  privacy: Privacy;
  completed: boolean;       // profile row + at least one photo
};

type PublicProfile = {
  userId: string;
  firstName: string;
  age: number;
  gender: Gender;
  bio: string;
  city: string;
  distanceKm: number | null; // rounded, minimum 1; null when unknown or hidden
  interests: Interest[];
  sharedInterestIds: number[];
  photos: Photo[];
  isDemo: boolean;           // seeded demo account
};

type MatchUser = { userId: string; firstName: string; age: number; photo: Photo | null; isDemo: boolean };

type Message = {
  id: string;
  matchId: string;
  senderUserId: string;
  body: string;
  createdAt: string;
  read: boolean;             // true once the recipient opened the conversation after it was sent
};

type MatchSummary = {
  id: string;
  createdAt: string;
  user: MatchUser;
  lastMessage: Message | null;
  unreadCount: number;
};

type Notification = {
  id: string;
  type: "match" | "message";
  title: string;
  body: string;
  data: { matchId?: string; userId?: string };
  isRead: boolean;
  createdAt: string;
};
```

## Health

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/health` | `{"status":"ok"}` when the database is reachable |

## Auth

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/auth/register` | `{email, password}` (8–128 chars) | 201 `AuthResponse`; 409 `email_taken` |
| POST | `/auth/login` | `{email, password}` | 200 `AuthResponse`; 401 `invalid_credentials` |
| POST | `/auth/refresh` | `{refreshToken}` | 200 `AuthResponse` (rotated refresh token); 401 |
| POST | `/auth/logout` | `{refreshToken}` | 204 |
| POST | `/auth/password/forgot` | `{email}` | 202 `{"status":"ok"}` always (no account enumeration). In `APP_ENV=development` without SMTP, the response also contains `devResetCode`. |
| POST | `/auth/password/reset` | `{email, code, password}` | 204; revokes every session. 400 `invalid_reset_code` |
| GET | `/me` | – | 200 `Me` |
| DELETE | `/me` | `{password}` | 204; deletes the account, profile, photos (files included), matches, messages, notifications. 401 `invalid_credentials` |

Auth endpoints are rate limited per IP.

## Profile

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/interests` | – | `{interests: Interest[]}` |
| GET | `/me/profile` | – | `MyProfile`; 404 `profile_not_found` before onboarding |
| PUT | `/me/profile` | `{firstName, birthdate, gender, bio, city, interestIds}` | `MyProfile` (creates on first call). Validation: first name 1–40 chars, age 18–100, bio ≤ 500, city ≤ 80, ≤ 10 interests |
| PUT | `/me/preferences` | `Preferences` | `MyProfile`. `interestedIn` non-empty, 18 ≤ minAge ≤ maxAge ≤ 100, 1 ≤ maxDistanceKm ≤ 500 |
| PUT | `/me/privacy` | `Privacy` | `MyProfile`. `isVisible=false` hides the profile from discovery (matches keep working) |
| PUT | `/me/location` | `{latitude, longitude}` | `MyProfile`. Coordinates are rounded to ~1 km before storage |
| DELETE | `/me/location` | – | `MyProfile` |
| GET | `/profiles/:userId` | – | `PublicProfile`; 404 when blocked, hidden (and not matched) or missing |

Profile writes return 409 `profile_not_found` when called before `PUT /me/profile`.

## Photos

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/me/photos` | multipart, field `photo` (JPEG/PNG/WebP, ≤ 8 MB) | 201 `Photo`; 409 `photo_limit` (max 6); 415 `unsupported_media_type`; 413 `file_too_large` |
| PUT | `/me/photos/:photoId` | multipart, field `photo` | 200 `Photo` (replaces the image, keeps position) |
| DELETE | `/me/photos/:photoId` | – | 204 (remaining photos are re-packed) |
| PUT | `/me/photos/order` | `{photoIds: string[]}` (all of the user's photos) | `{photos: Photo[]}` |
| GET | `/media/photos/:photoId?exp=…&sig=…` | – | `image/jpeg`. Requires a valid, unexpired signature (no bearer token needed so `<Image>` can load it) |

Uploads are decoded server-side, resized to at most 1600 px, and re-encoded as JPEG,
which strips EXIF metadata (including GPS tags).

## Discovery

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/discovery?limit=10` | – | `{profiles: PublicProfile[]}` (max 20). 409 `profile_incomplete` until the caller has a profile and a photo |
| POST | `/discovery/swipes` | `{targetUserId, action: "like" \| "pass"}` | `{matched: boolean, match: MatchSummary \| null}`; 409 `already_swiped`; 404 `profile_not_found` |

Discovery only returns profiles that are visible, have a photo, are not blocked in
either direction, have not been swiped by the caller, and match **both** users'
gender and age preferences (and distance when the caller shared a location).

## Matches & chat

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| GET | `/matches?limit=20&offset=0` | – | `{matches: MatchSummary[]}` ordered by latest activity |
| GET | `/matches/:matchId` | – | `MatchSummary` |
| DELETE | `/matches/:matchId` | – | 204 (unmatch: removes the conversation for both users) |
| GET | `/matches/:matchId/messages?limit=30&before=<messageId>` | – | `{messages: Message[], hasMore: boolean}` (chronological order) |
| POST | `/matches/:matchId/messages` | `{body}` (1–2000 chars) | 201 `Message` |
| POST | `/matches/:matchId/read` | – | 204 |
| POST | `/matches/:matchId/hide` | – | 204 (removes the conversation from the caller's list only; it reappears on a new message) |

Every match endpoint returns 404 when the caller is not a member of the match.

## Safety

| Method | Path | Body | Response |
| --- | --- | --- | --- |
| POST | `/blocks` | `{userId}` | 204; also removes any match between the two users |
| GET | `/blocks` | – | `{blocks: [{userId, firstName, createdAt}]}` |
| DELETE | `/blocks/:userId` | – | 204 |
| POST | `/reports` | `{userId, reason, details?}` | 201 `{id}`; also blocks the user. `reason` ∈ `fake_profile`, `inappropriate_content`, `harassment`, `spam`, `underage`, `other` |

## Notifications

| Method | Path | Response |
| --- | --- | --- |
| GET | `/notifications?limit=20&offset=0` | `{notifications: Notification[], unreadCount: number}` |
| POST | `/notifications/:id/read` | `Notification` |
| POST | `/notifications/read-all` | 204 |

Notifications are created by the server only (new match, new message).

## Realtime

1. `POST /realtime/ticket` (authenticated) → `{ticket, expiresAt}` — single use, valid 30 s.
2. Open a WebSocket to `GET /realtime?ticket=<ticket>` (use `ws://` / `wss://`).

Server → client frames are JSON `{type, data}`:

| type | data |
| --- | --- |
| `message.created` | `Message` |
| `messages.read` | `{matchId, readerUserId, readAt}` |
| `match.created` | `MatchSummary` (from the receiver's point of view) |
| `match.removed` | `{matchId}` |
| `notification.created` | `Notification` |

Events are fanned out through PostgreSQL `LISTEN/NOTIFY`, so several API instances
can run behind a load balancer.
