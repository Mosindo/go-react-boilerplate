// API smoke test of the critical journey, runnable against any environment:
// register → profile → photo → discovery → mutual like → match → chat → read
// → notifications → block → account deletion.
//   API_URL=http://localhost:18080 npm run e2e:smoke
const fs = require("fs");
const path = require("path");

const API = (process.env.API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Password123";
const PHOTO = fs.readFileSync(path.join(__dirname, "..", "e2e", "fixtures", "photo.jpg"));

function assert(condition, message) {
  if (!condition) {
    throw new Error(message);
  }
}

async function call(method, route, { token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${route}`, {
    method,
    headers,
    body: form ?? (body === undefined ? undefined : JSON.stringify(body))
  });
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  return { status: res.status, data };
}

async function expectStatus(promise, status, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.data)}`);
  return res.data;
}

async function member(name, gender, seeking) {
  const email = `smoke.${name.toLowerCase()}.${Date.now()}.${Math.floor(Math.random() * 1e6)}@smoke.test`;
  const session = await expectStatus(call("POST", "/auth/register", { body: { email, password: PASSWORD } }), 201, "register");
  const token = session.accessToken;
  await expectStatus(
    call("PUT", "/profile", {
      token,
      body: { firstName: name, birthdate: "1993-04-02", gender, bio: "Smoke test", interests: ["music"] }
    }),
    200,
    "profile"
  );
  await expectStatus(
    call("PUT", "/profile/preferences", {
      token,
      body: { interestedIn: [seeking], ageMin: 18, ageMax: 99, maxDistanceKm: 50, isDiscoverable: true, showDistance: true }
    }),
    200,
    "preferences"
  );
  await expectStatus(
    call("PUT", "/profile/location", { token, body: { latitude: 44.8378, longitude: -0.5792 } }),
    200,
    "location"
  );
  const form = new FormData();
  form.append("photo", new Blob([PHOTO], { type: "image/jpeg" }), "photo.jpg");
  await expectStatus(call("POST", "/photos", { token, form }), 201, "photo upload");
  return { id: session.user.id, token, email };
}

async function main() {
  console.log(`Smoke testing ${API}`);
  await expectStatus(call("GET", "/health"), 200, "health");

  const a = await member("Nina", "woman", "man");
  const b = await member("Omar", "man", "woman");

  const deck = await expectStatus(call("GET", "/discovery?limit=30", { token: a.token }), 200, "discovery");
  assert(
    deck.profiles.some((p) => p.userId === b.id),
    "discovery should include the compatible member"
  );

  const first = await expectStatus(call("POST", `/discovery/${b.id}/like`, { token: a.token }), 200, "like A→B");
  assert(!first.matched, "one-sided like must not match");
  const second = await expectStatus(call("POST", `/discovery/${a.id}/like`, { token: b.token }), 200, "like B→A");
  assert(second.matched && second.match.conversationId, "mutual like must match");
  const conversationId = second.match.conversationId;

  await expectStatus(
    call("POST", `/conversations/${conversationId}/messages`, { token: b.token, body: { body: "Bonjour !" } }),
    201,
    "send"
  );
  const page = await expectStatus(
    call("GET", `/conversations/${conversationId}/messages`, { token: a.token }),
    200,
    "read messages"
  );
  assert(page.messages.length === 1, "message should be listed");
  await expectStatus(call("POST", `/conversations/${conversationId}/read`, { token: a.token }), 204, "mark read");
  const notifications = await expectStatus(call("GET", "/notifications", { token: a.token }), 200, "notifications");
  assert(
    notifications.notifications.some((n) => n.type === "match"),
    "match notification expected"
  );

  await expectStatus(call("POST", "/blocks", { token: a.token, body: { userId: b.id } }), 204, "block");
  await expectStatus(call("GET", `/conversations/${conversationId}/messages`, { token: b.token }), 404, "blocked conversation");

  for (const m of [a, b]) {
    await expectStatus(call("DELETE", "/me", { token: m.token, body: { password: PASSWORD } }), 204, "delete account");
  }
  console.log("Smoke test passed: auth, profile, photos, discovery, match, chat, notifications, block, deletion.");
}

main().catch((error) => {
  console.error(error.message);
  process.exit(1);
});
