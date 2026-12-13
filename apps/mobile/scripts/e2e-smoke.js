// API smoke test of the critical dating flow against a running API:
// register -> profile -> photo -> discover -> like -> match -> chat -> read
// -> notifications -> block. Usage: API_URL=http://localhost:18080 npm run e2e:api
const { makePng } = require("./testImage");

const API = (process.env.API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Password123";

function email(prefix) {
  return `${prefix}_${Date.now()}_${Math.floor(Math.random() * 1e5)}@smoke.meetsme.test`;
}

async function call(method, path, { token, body, form } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${path}`, { method, headers, body: form ?? (body !== undefined ? JSON.stringify(body) : undefined) });
  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  return { status: res.status, data };
}

function expect(res, status, label) {
  if (res.status !== status) {
    throw new Error(`${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  }
  console.log(`  ✓ ${label}`);
  return res.data;
}

async function onboard(name, gender, interestedIn) {
  const auth = expect(
    await call("POST", "/auth/register", { body: { email: email(name.toLowerCase()), password: PASSWORD } }),
    201,
    `register ${name}`
  );
  const token = auth.accessToken;
  expect(
    await call("PUT", "/me/profile", {
      token,
      body: { firstName: name, birthdate: "1995-03-14", gender, bio: "Smoke test", city: "Smokeville" }
    }),
    200,
    `profile ${name}`
  );
  expect(
    await call("PUT", "/me/preferences", { token, body: { interestedIn, ageMin: 18, ageMax: 99, maxDistanceKm: 50 } }),
    200,
    `preferences ${name}`
  );
  expect(await call("PUT", "/me/location", { token, body: { latitude: -60.5, longitude: -100.25 } }), 200, `location ${name}`);
  const form = new FormData();
  form.append("photo", new Blob([makePng()], { type: "image/png" }), "photo.png");
  expect(await call("POST", "/me/photos", { token, form }), 201, `photo ${name}`);
  const me = expect(await call("GET", "/me", { token }), 200, `me ${name}`);
  if (!me.profileComplete) throw new Error(`${name} profile should be complete`);
  return { token, id: auth.user.id, name };
}

async function main() {
  console.log(`[e2e-smoke] API ${API}`);
  expect(await call("GET", "/health"), 200, "health");

  const ana = await onboard("Ana", "woman", ["man"]);
  const leo = await onboard("Leo", "man", ["woman"]);

  const feed = expect(await call("GET", "/discover", { token: ana.token }), 200, "discover");
  if (!feed.profiles.some((p) => p.userId === leo.id)) throw new Error("Leo should be in Ana's feed");

  const first = expect(
    await call("POST", "/swipes", { token: ana.token, body: { targetUserId: leo.id, action: "like" } }),
    200,
    "Ana likes Leo"
  );
  if (first.matched) throw new Error("one-sided like must not match");
  const likes = expect(await call("GET", "/likes", { token: leo.token }), 200, "Leo sees likes");
  if (!likes.profiles.some((p) => p.userId === ana.id)) throw new Error("Leo should see Ana's like");

  const match = expect(
    await call("POST", "/swipes", { token: leo.token, body: { targetUserId: ana.id, action: "like" } }),
    200,
    "Leo likes back"
  );
  if (!match.matched) throw new Error("mutual like must match");
  const conv = match.match.conversationId;

  expect(
    await call("POST", `/conversations/${conv}/messages`, { token: ana.token, body: { body: "Salut Leo !" } }),
    201,
    "Ana sends a message"
  );
  const thread = expect(await call("GET", `/conversations/${conv}/messages`, { token: leo.token }), 200, "Leo reads the thread");
  if (thread.messages[0]?.body !== "Salut Leo !") throw new Error("message not delivered");
  expect(await call("POST", `/conversations/${conv}/read`, { token: leo.token }), 204, "Leo marks as read");

  const notifs = expect(await call("GET", "/notifications", { token: ana.token }), 200, "Ana notifications");
  const matchNotif = notifs.notifications.find((n) => n.type === "match.new");
  if (!matchNotif) throw new Error("Ana should be notified of the match");
  expect(await call("POST", `/notifications/${matchNotif.id}/read`, { token: ana.token }), 204, "notification read");

  expect(await call("POST", "/blocks", { token: ana.token, body: { userId: leo.id } }), 204, "Ana blocks Leo");
  expect(await call("GET", `/conversations/${conv}/messages`, { token: leo.token }), 404, "blocked conversation is closed");

  for (const u of [ana, leo]) {
    expect(await call("DELETE", "/me", { token: u.token, body: { password: PASSWORD } }), 204, `cleanup ${u.name}`);
  }
  console.log("[e2e-smoke] OK");
}

main().catch((error) => {
  console.error(`[e2e-smoke] FAILED: ${error.message}`);
  process.exit(1);
});
