/*
 * Cross-platform API smoke test of the critical dating flow:
 * register x2 -> complete profiles (incl. photo) -> discovery -> mutual like -> match -> chat -> notifications.
 *
 * Usage: MOBILE_E2E_API_URL=http://<LAN_IP>:18080 npm run e2e:api
 */
const zlib = require("zlib");

const API = (process.env.MOBILE_E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(
  /\/+$/,
  ""
);
const PASSWORD = "Password123";
const run = Date.now().toString(36);

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function call(method, path, { token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${path}`, {
    method,
    headers,
    body: form ?? (body !== undefined ? JSON.stringify(body) : undefined)
  });
  const text = await res.text();
  return { status: res.status, data: text ? JSON.parse(text) : null };
}

function png(w, h) {
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (buf) => {
    let c = 0xffffffff;
    for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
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
  const row = Buffer.alloc(1 + w * 3, 120);
  row[0] = 0; // PNG filter type "none"
  const raw = Buffer.concat(Array.from({ length: h }, () => row));
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function createUser(name, gender, seeking) {
  const reg = await call("POST", "/auth/register", {
    body: { email: `${name.toLowerCase()}.${run}@smoke.test`, password: PASSWORD }
  });
  assert(reg.status === 201, `register ${name}: ${reg.status} ${JSON.stringify(reg.data)}`);
  const token = reg.data.accessToken;
  const patch = await call("PATCH", "/profile/me", {
    token,
    body: { firstName: name, birthdate: "1992-03-04", gender }
  });
  assert(patch.status === 200, `profile ${name}: ${patch.status}`);
  const prefs = await call("PUT", "/profile/me/preferences", {
    token,
    body: { interestedIn: [seeking], ageMin: 18, ageMax: 99, maxDistanceKm: 50 }
  });
  assert(prefs.status === 200, `preferences ${name}: ${prefs.status}`);
  const form = new FormData();
  form.append("photo", new Blob([png(300, 300)], { type: "image/png" }), "photo.png");
  const photo = await call("POST", "/profile/me/photos", { token, form });
  assert(photo.status === 201, `photo ${name}: ${photo.status} ${JSON.stringify(photo.data)}`);
  return { token, id: reg.data.user.id, name };
}

async function main() {
  console.log(`[smoke] API ${API}`);
  assert((await call("GET", "/health")).status === 200, "health check failed");
  const suffix = Array.from(String(Date.now()).slice(-5), (d) => "abcdefghij"[Number(d)]).join("");
  const a = await createUser(`Smokea${suffix}`, "woman", "man");
  const b = await createUser(`Smokeb${suffix}`, "man", "woman");

  const like1 = await call("POST", "/swipes", { token: a.token, body: { targetUserId: b.id, direction: "like" } });
  assert(like1.status === 200 && like1.data.matched === false, `first like: ${JSON.stringify(like1.data)}`);
  const like2 = await call("POST", "/swipes", { token: b.token, body: { targetUserId: a.id, direction: "like" } });
  assert(
    like2.status === 200 && like2.data.matched === true,
    `second like should match: ${JSON.stringify(like2.data)}`
  );
  const matchId = like2.data.match.id;

  const sent = await call("POST", `/matches/${matchId}/messages`, { token: b.token, body: { body: "Bonjour !" } });
  assert(sent.status === 201, `send: ${sent.status}`);
  const list = await call("GET", `/matches/${matchId}/messages`, { token: a.token });
  assert(list.status === 200 && list.data.messages.some((m) => m.body === "Bonjour !"), "message not received");
  const read = await call("POST", `/matches/${matchId}/read`, { token: a.token });
  assert(read.status === 200, `read: ${read.status}`);
  const notifications = await call("GET", "/notifications", { token: a.token });
  assert(
    notifications.data.notifications.some((n) => n.type === "match"),
    "match notification missing"
  );

  for (const u of [a, b]) {
    const del = await call("DELETE", "/me", { token: u.token, body: { password: PASSWORD } });
    assert(del.status === 204, `delete ${u.name}: ${del.status}`);
  }
  console.log("[smoke] OK: register, profile, photo, like, match, chat, read receipt, notifications, account deletion");
}

main().catch((error) => {
  console.error(`[smoke] FAILED: ${error.message}`);
  process.exit(1);
});
