/**
 * API smoke test of the critical journey, with no dependency beyond Node 20+:
 * health -> register x2 -> profiles -> photos -> discovery -> like -> match
 * -> chat (send/read) -> notifications -> block -> account deletion.
 *
 *   MOBILE_E2E_API_URL=http://<LAN_IP>:18080 npm run e2e:api
 */
const API = process.env.MOBILE_E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080";
const PASSWORD = "Password123";
const stamp = `${Date.now()}${Math.floor(Math.random() * 1000)}`;

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function call(path, { method = "GET", token, body, form, expect = [200, 201, 204] } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${path}`, { method, headers, body: form ?? (body ? JSON.stringify(body) : undefined) });
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  assert(expect.includes(res.status), `${method} ${path}: expected ${expect.join("/")}, got ${res.status} ${text}`);
  return data;
}

// Minimal valid 256x256 PNG (solid color), generated without dependencies.
function png(size, rgb) {
  const zlib = require("zlib");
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
  const header = Buffer.alloc(13);
  header.writeUInt32BE(size, 0);
  header.writeUInt32BE(size, 4);
  header[8] = 8;
  header[9] = 2;
  const row = Buffer.concat([Buffer.from([0]), Buffer.alloc(size * 3, Buffer.from(rgb))]);
  const raw = Buffer.concat(Array.from({ length: size }, () => row));
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

async function member(name, gender, interestedIn, rgb) {
  const email = `smoke.${name.toLowerCase()}.${stamp}@test.invalid`;
  const session = await call("/auth/register", { method: "POST", body: { email, password: PASSWORD } });
  const token = session.accessToken;
  await call("/profile", {
    method: "PUT",
    token,
    body: { firstName: name, birthDate: "1993-06-01", gender, interestedIn, interests: ["travel"], maxDistanceKm: 20 }
  });
  await call("/profile/location", { method: "PUT", token, body: { latitude: 45.764, longitude: 4.8357 } });
  const form = new FormData();
  form.append("file", new Blob([png(256, rgb)], { type: "image/png" }), "photo.png");
  await call("/photos", { method: "POST", token, form });
  return { email, token, id: session.user.id };
}

async function main() {
  console.log(`[smoke] API ${API}`);
  const health = await call("/health");
  assert(health.status === "ok", "health is not ok");

  const ana = await member("Ana", "woman", ["man"], [220, 120, 90]);
  const leo = await member("Leo", "man", ["woman"], [90, 120, 220]);
  console.log("[smoke] members onboarded");

  await call("/auth/login", { method: "POST", body: { email: ana.email, password: PASSWORD } });
  const me = await call("/me", { token: ana.token });
  assert(me.id === ana.id, "me mismatch");

  const deck = await call("/discovery?limit=30", { token: ana.token });
  assert(
    deck.profiles.some((p) => p.userId === leo.id),
    "Leo should be in Ana's deck"
  );
  const leoCard = deck.profiles.find((p) => p.userId === leo.id);
  assert(leoCard.photos.length === 1 && leoCard.distanceKm >= 1, "card must expose photos and an approximate distance");

  const first = await call(`/discovery/${leo.id}/like`, { method: "POST", token: ana.token });
  assert(!first.matched, "one-sided like must not match");
  await call(`/discovery/${leo.id}/like`, { method: "POST", token: ana.token, expect: [409] });
  const second = await call(`/discovery/${ana.id}/like`, { method: "POST", token: leo.token });
  assert(second.matched && second.match.conversationId, "mutual like must match");
  const conversationId = second.match.conversationId;
  console.log("[smoke] match created");

  await call(`/conversations/${conversationId}/messages`, { method: "POST", token: leo.token, body: { body: "Salut Ana !" } });
  const inbox = await call("/conversations", { token: ana.token });
  assert(inbox.conversations[0].unreadCount === 1, "Ana should have one unread message");
  const page = await call(`/conversations/${conversationId}/messages`, { token: ana.token });
  assert(page.messages[0].body === "Salut Ana !", "message body mismatch");
  await call(`/conversations/${conversationId}/read`, { method: "POST", token: ana.token });
  const leoView = await call(`/conversations/${conversationId}/messages`, { token: leo.token });
  assert(leoView.otherLastReadAt, "Leo should see the read receipt");
  console.log("[smoke] chat send/read ok");

  const notifications = await call("/notifications", { token: ana.token });
  assert(
    notifications.notifications.some((n) => n.type === "match"),
    "match notification expected"
  );
  await call("/notifications/read-all", { method: "POST", token: ana.token });

  await call("/blocks", { method: "POST", token: ana.token, body: { userId: leo.id } });
  await call(`/conversations/${conversationId}/messages`, { token: leo.token, expect: [404] });
  console.log("[smoke] block ok");

  for (const m of [ana, leo]) {
    await call("/me", { method: "DELETE", token: m.token, body: { password: PASSWORD } });
  }
  await call("/me", { token: ana.token, expect: [401] });
  console.log("[smoke] PASS");
}

main().catch((error) => {
  console.error(`[smoke] FAIL: ${error.message}`);
  process.exit(1);
});
