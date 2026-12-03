// API smoke test against a running instance (Node 20+, no dependencies).
//   node scripts/smoke-api.mjs [http://localhost:18080]
// Creates two throwaway members, makes them match and exchange a message,
// then deletes both accounts.
import { Buffer } from "node:buffer";
import { deflateSync } from "node:zlib";

const API = (process.argv[2] ?? process.env.API_URL ?? "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Password123";

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

async function call(method, path, { token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body) headers["Content-Type"] = "application/json";
  const res = await fetch(API + path, { method, headers, body: form ?? (body ? JSON.stringify(body) : undefined) });
  const text = await res.text();
  return { status: res.status, data: text ? JSON.parse(text) : null };
}

async function expect(status, promise, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  console.log(`  ✓ ${label}`);
  return res.data;
}

// Small valid PNG generated without dependencies.
function png() {
  const w = 32;
  const h = 40;
  const table = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (buf) => {
    let c = 0xffffffff;
    for (const x of buf) c = table[(c ^ x) & 0xff] ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const td = Buffer.concat([Buffer.from(type), data]);
    const c = Buffer.alloc(4);
    c.writeUInt32BE(crc(td));
    return Buffer.concat([len, td, c]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  const raw = Buffer.alloc((w * 3 + 1) * h, 120);
  for (let y = 0; y < h; y++) raw[y * (w * 3 + 1)] = 0;
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function member(name, gender, interestedIn, lat) {
  const email = `smoke.${name.toLowerCase()}.${Date.now()}@test.lueur.invalid`;
  const auth = await expect(
    201,
    call("POST", "/auth/register", { body: { email, password: PASSWORD } }),
    `register ${name}`
  );
  const token = auth.accessToken;
  const profile = { firstName: name, birthdate: "1992-05-04", gender, bio: "Smoke test", interests: ["music"] };
  await expect(200, call("PUT", "/me/profile", { token, body: profile }), `${name} profile`);
  const prefs = { interestedIn: [interestedIn], minAge: 18, maxAge: 99, maxDistanceKm: 5 };
  await expect(200, call("PUT", "/me/preferences", { token, body: prefs }), `${name} preferences`);
  const location = { latitude: lat, longitude: 1.11, city: "Smoke" };
  await expect(200, call("PUT", "/me/location", { token, body: location }), `${name} location`);
  const form = new FormData();
  form.append("photo", new Blob([png()], { type: "image/png" }), "photo.png");
  await expect(201, call("POST", "/me/photos", { token, form }), `${name} photo`);
  return { id: auth.user.id, token };
}

async function main() {
  console.log(`Smoke testing ${API}`);
  await expect(200, call("GET", "/health"), "health");
  // A random remote area so existing members do not interfere.
  const lat = -80 + Math.random() * 10;
  const a = await member("Ana", "woman", "man", lat);
  const b = await member("Ben", "man", "woman", lat);

  const feed = await expect(200, call("GET", "/discover", { token: a.token }), "discover");
  assert(
    feed.profiles.some((p) => p.id === b.id),
    "Ana should discover Ben"
  );
  await expect(
    200,
    call("POST", "/swipes", { token: a.token, body: { targetId: b.id, direction: "like" } }),
    "Ana likes Ben"
  );
  const swipe = await expect(
    201,
    call("POST", "/swipes", { token: b.token, body: { targetId: a.id, direction: "like" } }),
    "Ben likes Ana -> match"
  );
  const matchId = swipe.match.id;
  await expect(
    201,
    call("POST", `/matches/${matchId}/messages`, { token: b.token, body: { body: "Hello!" } }),
    "Ben sends a message"
  );
  const page = await expect(200, call("GET", `/matches/${matchId}/messages`, { token: a.token }), "Ana reads messages");
  assert(page.messages.length === 1, "one message expected");
  await expect(200, call("GET", "/notifications", { token: a.token }), "notifications");

  await expect(204, call("DELETE", "/me", { token: a.token, body: { password: PASSWORD } }), "delete Ana");
  await expect(204, call("DELETE", "/me", { token: b.token, body: { password: PASSWORD } }), "delete Ben");
  console.log("Smoke test passed.");
}

main().catch((error) => {
  console.error(error.message);
  process.exit(1);
});
