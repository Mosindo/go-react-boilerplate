/**
 * API smoke test of the critical dating journey against a running API:
 * register → profile → photo → discovery → like → match → chat → read →
 * notifications → block → account deletion.
 *
 *   MOBILE_E2E_API_URL=http://localhost:18080 npm run e2e:smoke
 */
const { makePng, uniqueEmail } = require("../e2e/fixtures");

const API = (process.env.MOBILE_E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(
  /\/+$/,
  ""
);
const PASSWORD = "Password123";

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function call(method, path, { token, body, form } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${path}`, {
    method,
    headers,
    body: form ?? (body !== undefined ? JSON.stringify(body) : undefined)
  });
  const text = await res.text();
  let payload = null;
  try {
    payload = text ? JSON.parse(text) : null;
  } catch {
    payload = text;
  }
  return { status: res.status, payload };
}

async function expectStatus(promise, status, label) {
  const res = await promise;
  assert(res.status === status, `${label}: expected ${status}, got ${res.status} ${JSON.stringify(res.payload)}`);
  console.log(`  ✓ ${label}`);
  return res.payload;
}

async function member(name, gender, interestedIn, lat) {
  const email = uniqueEmail(`smoke_${name.toLowerCase()}`);
  const auth = await expectStatus(
    call("POST", "/auth/register", { body: { email, password: PASSWORD } }),
    201,
    `register ${name}`
  );
  const token = auth.accessToken;
  await expectStatus(
    call("PUT", "/me/profile", {
      token,
      body: {
        firstName: name,
        birthdate: "1993-05-20",
        gender,
        bio: `Smoke ${name}`,
        relationshipGoal: "long_term",
        city: "",
        interests: ["music", "travel"]
      }
    }),
    200,
    `profile ${name}`
  );
  await expectStatus(
    call("PUT", "/me/location", { token, body: { latitude: lat, longitude: 5.37 } }),
    204,
    `location ${name}`
  );
  await expectStatus(
    call("PUT", "/me/preferences", {
      token,
      body: { interestedIn, minAge: 18, maxAge: 99, maxDistanceKm: 50, discoverable: true, showDistance: true }
    }),
    200,
    `preferences ${name}`
  );
  const form = new FormData();
  form.append("photo", new Blob([makePng()], { type: "image/png" }), "photo.png");
  await expectStatus(call("POST", "/me/photos", { token, form }), 201, `photo ${name}`);
  return { email, token, id: auth.user.id };
}

async function main() {
  console.log(`[e2e-smoke] API ${API}`);
  await expectStatus(call("GET", "/health"), 200, "health");

  const lat = 43.29 + Math.random() / 100;
  const a = await member("Ana", "woman", ["man"], lat);
  const b = await member("Bastien", "man", ["woman"], lat + 0.03);

  const discovery = await expectStatus(call("GET", "/discovery?limit=30", { token: a.token }), 200, "discovery");
  assert(
    discovery.profiles.some((p) => p.userId === b.id),
    "Ana should discover Bastien"
  );
  assert(!JSON.stringify(discovery).includes("latitude"), "coordinates must never leak");

  await expectStatus(
    call("POST", "/swipes", { token: a.token, body: { targetUserId: b.id, action: "like" } }),
    200,
    "Ana likes Bastien"
  );
  const swipe = await expectStatus(
    call("POST", "/swipes", { token: b.token, body: { targetUserId: a.id, action: "like" } }),
    201,
    "Bastien likes back → match"
  );
  assert(swipe.matched && swipe.match.conversationId, "expected a match");
  const conv = swipe.match.conversationId;

  await expectStatus(
    call("POST", `/conversations/${conv}/messages`, { token: a.token, body: { content: "Salut Bastien !" } }),
    201,
    "Ana sends a message"
  );
  const page = await expectStatus(
    call("GET", `/conversations/${conv}/messages`, { token: b.token }),
    200,
    "Bastien reads messages"
  );
  assert(page.messages.at(-1).content === "Salut Bastien !", "message must be delivered");
  await expectStatus(call("POST", `/conversations/${conv}/read`, { token: b.token }), 200, "mark read");

  const notifs = await expectStatus(call("GET", "/notifications", { token: a.token }), 200, "notifications");
  assert(
    notifs.notifications.some((n) => n.type === "match"),
    "match notification expected"
  );

  await expectStatus(call("POST", "/blocks", { token: b.token, body: { userId: a.id } }), 204, "Bastien blocks Ana");
  await expectStatus(
    call("GET", `/conversations/${conv}/messages`, { token: a.token }),
    404,
    "blocked conversation is closed"
  );

  for (const m of [a, b]) {
    await expectStatus(
      call("DELETE", "/me", { token: m.token, body: { password: PASSWORD } }),
      204,
      "account deletion"
    );
  }
  console.log("[e2e-smoke] PASS");
}

main().catch((err) => {
  console.error(`[e2e-smoke] FAIL: ${err.message}`);
  process.exit(1);
});
