// API smoke test for the critical dating flow, using only Node 20+ built-ins.
// register x2 -> profile -> photo -> preferences -> discovery -> mutual like -> match
// -> message -> read receipt -> notifications -> cleanup (account deletion).
const { Buffer } = require("buffer");
const zlib = require("zlib");

const API_BASE_URL = (process.env.MOBILE_E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Smoke-test-password-1";

function log(step) {
  process.stdout.write(`✓ ${step}\n`);
}

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

function uniqueEmail(prefix) {
  return `${prefix}.${Date.now()}.${Math.floor(Math.random() * 1e6)}@smoke.lueur.invalid`;
}

// Minimal PNG encoder (solid colour, RGB) so uploads need no fixture files.
const CRC_TABLE = Array.from({ length: 256 }, (_, n) => {
  let c = n;
  for (let k = 0; k < 8; k += 1) {
    c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
  }
  return c >>> 0;
});

function crc32(buffer) {
  let crc = 0xffffffff;
  for (const byte of buffer) {
    crc = CRC_TABLE[(crc ^ byte) & 0xff] ^ (crc >>> 8);
  }
  return (crc ^ 0xffffffff) >>> 0;
}

function chunk(type, data) {
  const length = Buffer.alloc(4);
  length.writeUInt32BE(data.length);
  const typed = Buffer.concat([Buffer.from(type, "ascii"), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(typed));
  return Buffer.concat([length, typed, crc]);
}

function solidPng(size, [r, g, b]) {
  const header = Buffer.alloc(13);
  header.writeUInt32BE(size, 0);
  header.writeUInt32BE(size, 4);
  header[8] = 8; // bit depth
  header[9] = 2; // truecolour
  const row = Buffer.alloc(1 + size * 3);
  for (let x = 0; x < size; x += 1) {
    row[1 + x * 3] = r;
    row[2 + x * 3] = g;
    row[3 + x * 3] = b;
  }
  const raw = Buffer.concat(Array.from({ length: size }, () => row));
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function request(path, { method = "GET", token, json, form } = {}) {
  const headers = { Accept: "application/json" };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  let body;
  if (json !== undefined) {
    headers["Content-Type"] = "application/json";
    body = JSON.stringify(json);
  } else if (form) {
    body = form;
  }
  const response = await fetch(`${API_BASE_URL}${path}`, { method, headers, body });
  const text = await response.text();
  let payload = null;
  try {
    payload = text ? JSON.parse(text) : null;
  } catch {
    payload = text;
  }
  return { status: response.status, payload };
}

async function expectStatus(promise, expected, label) {
  const result = await promise;
  assert(result.status === expected, `${label}: expected ${expected}, got ${result.status} ${JSON.stringify(result.payload)}`);
  return result.payload;
}

async function createMember(prefix, gender, interestedIn, color) {
  const email = uniqueEmail(prefix);
  const auth = await expectStatus(request("/auth/register", { method: "POST", json: { email, password: PASSWORD } }), 201, `register ${prefix}`);
  const token = auth.accessToken;
  assert(auth.user.profileCompleted === false, "new account should not have a completed profile");

  const interests = await expectStatus(request("/interests", { token }), 200, "list interests");
  const interestIds = interests.interests.slice(0, 3).map((interest) => interest.id);

  await expectStatus(
    request("/me/profile", {
      method: "PUT",
      token,
      json: { firstName: prefix, birthdate: "1994-05-17", gender, bio: "Smoke test profile", city: "Lyon", interestIds }
    }),
    200,
    `save profile ${prefix}`
  );
  await expectStatus(
    request("/me/preferences", { method: "PUT", token, json: { interestedIn, minAge: 18, maxAge: 99, maxDistanceKm: 50 } }),
    200,
    `save preferences ${prefix}`
  );
  await expectStatus(request("/me/location", { method: "PUT", token, json: { latitude: 45.764, longitude: 4.8357 } }), 200, `save location ${prefix}`);

  const form = new FormData();
  form.append("photo", new Blob([solidPng(320, color)], { type: "image/png" }), "smoke.png");
  const photo = await expectStatus(request("/me/photos", { method: "POST", token, form }), 201, `upload photo ${prefix}`);
  assert(typeof photo.url === "string" && photo.url.startsWith("/media/photos/"), "photo url should be a signed relative path");

  const me = await expectStatus(request("/me", { token }), 200, `me ${prefix}`);
  assert(me.profileCompleted === true, "profile should be completed after a photo upload");
  return { email, token, userId: auth.user.id, photo };
}

async function main() {
  process.stdout.write(`Lueur API smoke test against ${API_BASE_URL}\n`);
  await expectStatus(request("/health"), 200, "health");
  log("health");

  // Opposite-gender pair with matching preferences, unlikely to collide with other data.
  const alice = await createMember("Alice", "woman", ["man"], [217, 101, 75]);
  const bruno = await createMember("Bruno", "man", ["woman"], [94, 140, 106]);
  log("two members registered with profiles, preferences, location and photos");

  const media = await fetch(`${API_BASE_URL}${alice.photo.url}`);
  assert(media.status === 200 && (media.headers.get("content-type") || "").startsWith("image/jpeg"), "signed photo should be served as JPEG");
  const tampered = await fetch(`${API_BASE_URL}${alice.photo.url.replace(/sig=[^&]+/, "sig=bad")}`);
  assert(tampered.status === 403 || tampered.status === 404, `tampered photo signature should be rejected, got ${tampered.status}`);
  log("photo served via signed URL, tampered signature rejected");

  const discovered = await expectStatus(request("/discovery?limit=20", { token: alice.token }), 200, "alice discovery");
  const card = discovered.profiles.find((profile) => profile.userId === bruno.userId);
  assert(card, "alice should discover bruno");
  assert(card.distanceKm === null || card.distanceKm >= 1, "distance must be rounded");
  log("discovery returns the compatible member");

  const first = await expectStatus(
    request("/discovery/swipes", { method: "POST", token: alice.token, json: { targetUserId: bruno.userId, action: "like" } }),
    200,
    "alice likes bruno"
  );
  assert(first.matched === false, "one-sided like must not match");
  await expectStatus(
    request("/discovery/swipes", { method: "POST", token: alice.token, json: { targetUserId: bruno.userId, action: "like" } }),
    409,
    "duplicate like"
  );
  const second = await expectStatus(
    request("/discovery/swipes", { method: "POST", token: bruno.token, json: { targetUserId: alice.userId, action: "like" } }),
    200,
    "bruno likes alice"
  );
  assert(second.matched === true && second.match && second.match.id, "mutual like must create a match");
  const matchId = second.match.id;
  log("mutual like creates exactly one match");

  const again = await expectStatus(request("/discovery?limit=20", { token: alice.token }), 200, "alice discovery after swipe");
  assert(!again.profiles.some((profile) => profile.userId === bruno.userId), "swiped profiles must not reappear");
  log("swiped profile no longer shown");

  const message = await expectStatus(
    request(`/matches/${matchId}/messages`, { method: "POST", token: alice.token, json: { body: "Hello from the smoke test" } }),
    201,
    "send message"
  );
  const brunoMatches = await expectStatus(request("/matches", { token: bruno.token }), 200, "bruno matches");
  const summary = brunoMatches.matches.find((match) => match.id === matchId);
  assert(summary && summary.unreadCount === 1, "recipient should see one unread message");
  const thread = await expectStatus(request(`/matches/${matchId}/messages`, { token: bruno.token }), 200, "bruno reads thread");
  assert(thread.messages.some((item) => item.id === message.id), "recipient should receive the message");
  await expectStatus(request(`/matches/${matchId}/read`, { method: "POST", token: bruno.token }), 204, "mark read");
  const aliceThread = await expectStatus(request(`/matches/${matchId}/messages`, { token: alice.token }), 200, "alice thread");
  assert(aliceThread.messages.find((item) => item.id === message.id).read === true, "sender should see the read receipt");
  log("message delivered, unread count and read receipt correct");

  const outsider = await expectStatus(
    request("/auth/register", { method: "POST", json: { email: uniqueEmail("outsider"), password: PASSWORD } }),
    201,
    "register outsider"
  );
  await expectStatus(request(`/matches/${matchId}/messages`, { token: outsider.accessToken }), 404, "outsider cannot read messages");
  log("non-members cannot read the conversation");

  const notifications = await expectStatus(request("/notifications", { token: bruno.token }), 200, "bruno notifications");
  assert(notifications.notifications.some((item) => item.type === "match"), "match notification expected");
  assert(notifications.notifications.some((item) => item.type === "message"), "message notification expected");
  await expectStatus(request("/notifications/read-all", { method: "POST", token: bruno.token }), 204, "read all notifications");
  const cleared = await expectStatus(request("/notifications", { token: bruno.token }), 200, "notifications after read-all");
  assert(cleared.unreadCount === 0, "unread count should be zero after read-all");
  log("notifications created and read flow works");

  for (const member of [alice, bruno]) {
    await expectStatus(request("/me", { method: "DELETE", token: member.token, json: { password: PASSWORD } }), 204, "delete account");
  }
  await expectStatus(request("/me", { method: "DELETE", token: outsider.accessToken, json: { password: PASSWORD } }), 204, "delete outsider");
  log("test accounts deleted");

  process.stdout.write("Smoke test passed.\n");
}

main().catch((error) => {
  process.stderr.write(`Smoke test failed: ${error.message}\n`);
  process.exit(1);
});
