#!/usr/bin/env node
// End-to-end smoke test of a running API (no dependencies, Node >= 20).
// Exercises the critical journey: register -> profile -> photo -> discover
// -> like -> match -> conversation -> notifications -> block -> delete.
//
//   API_URL=http://localhost:18080 node scripts/smoke-api.mjs
import { deflateSync } from "node:zlib";

const API = (process.env.API_URL ?? "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "SmokeTest123";
const run = `${Date.now().toString(36)}${Math.floor(Math.random() * 1e6).toString(36)}`;

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function call(method, path, { token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload;
  if (form) payload = form;
  else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }
  const res = await fetch(`${API}${path}`, { method, headers, body: payload });
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  return { status: res.status, data };
}

async function expect(status, promise, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  console.log(`  ok  ${label}`);
  return res.data;
}

// Minimal PNG encoder for a 300x300 gradient (valid image for the upload pipeline).
function crc32(buf) {
  let c = ~0;
  for (const b of buf) {
    c ^= b;
    for (let k = 0; k < 8; k++) c = (c >>> 1) ^ (0xedb88320 & -(c & 1));
  }
  return ~c >>> 0;
}
function chunk(type, data) {
  const len = Buffer.alloc(4);
  len.writeUInt32BE(data.length);
  const td = Buffer.concat([Buffer.from(type), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(td));
  return Buffer.concat([len, td, crc]);
}
function png(size = 300) {
  const raw = Buffer.alloc((size * 3 + 1) * size);
  for (let y = 0; y < size; y++) {
    raw[y * (size * 3 + 1)] = 0;
    for (let x = 0; x < size; x++) {
      const o = y * (size * 3 + 1) + 1 + x * 3;
      raw[o] = 200;
      raw[o + 1] = (x * 255) / size;
      raw[o + 2] = (y * 255) / size;
    }
  }
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(size, 0);
  ihdr.writeUInt32BE(size, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function onboard(name, gender, interestedIn) {
  const email = `smoke-${name.toLowerCase()}-${run}@example.com`;
  const s = await expect(201, call("POST", "/auth/register", { body: { email, password: PASSWORD } }), `register ${name}`);
  await expect(
    200,
    call("PUT", "/profile", {
      token: s.accessToken,
      body: {
        firstName: name,
        birthdate: "1994-02-11",
        gender,
        bio: "Compte de test automatique",
        city: "Smokeville",
        interestIds: [1, 2],
        preferences: { interestedIn, ageMin: 18, ageMax: 99, maxDistanceKm: 10 }
      }
    }),
    `profile ${name}`
  );
  await expect(204, call("PUT", "/profile/location", { token: s.accessToken, body: { latitude: -54.43, longitude: 3.4 } }), `location ${name}`);
  const form = new FormData();
  form.append("photo", new Blob([png()], { type: "image/png" }), "photo.png");
  await expect(201, call("POST", "/photos", { token: s.accessToken, form }), `photo ${name}`);
  return { ...s, name };
}

async function main() {
  console.log(`[smoke] API ${API}`);
  await expect(200, call("GET", "/health"), "health");

  // Remote coordinates (Bouvet Island) keep smoke accounts away from real members.
  const a = await onboard("Ava", "woman", ["man"]);
  const b = await onboard("Ben", "man", ["woman"]);

  const feed = await expect(200, call("GET", "/discover", { token: a.accessToken }), "discover");
  assert(feed.profiles.some((p) => p.userId === b.user.id), "Ben should be in Ava's feed");

  const like1 = await expect(200, call("POST", "/swipes", { token: a.accessToken, body: { targetUserId: b.user.id, action: "like" } }), "Ava likes Ben");
  assert(!like1.matched, "no match yet");
  const likes = await expect(200, call("GET", "/likes", { token: b.accessToken }), "Ben sees likes");
  assert(likes.likes.some((l) => l.userId === a.user.id), "Ava in Ben's likes");
  const like2 = await expect(200, call("POST", "/swipes", { token: b.accessToken, body: { targetUserId: a.user.id, action: "like" } }), "Ben likes Ava");
  assert(like2.matched && like2.match?.id, "should match");
  const matchId = like2.match.id;

  await expect(201, call("POST", `/conversations/${matchId}/messages`, { token: a.accessToken, body: { body: "Bonjour Ben !" } }), "send message");
  const msgs = await expect(200, call("GET", `/conversations/${matchId}/messages`, { token: b.accessToken }), "read messages");
  assert(msgs.messages[0]?.body === "Bonjour Ben !", "message content");
  await expect(204, call("POST", `/conversations/${matchId}/read`, { token: b.accessToken }), "mark read");

  const notifs = await expect(200, call("GET", "/notifications", { token: a.accessToken }), "notifications");
  assert(notifs.notifications.some((n) => n.type === "match"), "match notification");
  await expect(204, call("POST", "/notifications/read-all", { token: a.accessToken }), "notifications read-all");

  await expect(201, call("POST", "/reports", { token: b.accessToken, body: { userId: a.user.id, reason: "other", details: "smoke" } }), "report + block");
  await expect(404, call("GET", `/conversations/${matchId}/messages`, { token: a.accessToken }), "conversation removed after block");

  for (const s of [a, b]) {
    await expect(204, call("DELETE", "/me", { token: s.accessToken, body: { password: PASSWORD } }), `delete ${s.name}`);
  }
  console.log("[smoke] PASS");
}

main().catch((err) => {
  console.error(`[smoke] FAIL: ${err.message}`);
  process.exit(1);
});
