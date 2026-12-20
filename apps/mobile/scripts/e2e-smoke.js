// End-to-end API smoke test for the full Meetsme flow.
// Usage: MOBILE_E2E_API_URL=http://localhost:18080 npm run e2e:api
const { makePng } = require("../e2e/lib/png");

const API = (process.env.MOBILE_E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Sm0ke-test-pass";

let step = 0;
function log(message) {
  step += 1;
  console.log(`[${String(step).padStart(2, "0")}] ${message}`);
}

function assert(condition, message) {
  if (!condition) throw new Error(`Assertion failed: ${message}`);
}

async function call(method, path, { token, body, form, expect } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload;
  if (form) {
    payload = form;
  } else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }
  let response = await fetch(`${API}${path}`, { method, headers, body: payload });
  // Auth endpoints are rate limited per IP (10/min); honour Retry-After instead of failing.
  for (let retry = 0; response.status === 429 && retry < 2; retry += 1) {
    const waitSeconds = Math.min(65, Number(response.headers.get("retry-after")) || 30);
    console.log(`     rate limited on ${method} ${path}, waiting ${waitSeconds}s`);
    await new Promise((resolveWait) => setTimeout(resolveWait, waitSeconds * 1000));
    response = await fetch(`${API}${path}`, { method, headers, body: payload });
  }
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }
  if (expect !== undefined && response.status !== expect) {
    throw new Error(`${method} ${path}: expected ${expect}, got ${response.status} ${text.slice(0, 300)}`);
  }
  return { status: response.status, data };
}

function uniqueEmail(prefix) {
  return `${prefix}.${Date.now()}.${Math.floor(Math.random() * 1e6)}@e2e.meetsme.test`;
}

function birthdate(age) {
  const d = new Date();
  return `${d.getFullYear() - age}-03-15`;
}

async function createUser(prefix, { firstName, gender, interestedIn, age, seed }) {
  const email = uniqueEmail(prefix);
  const registered = await call("POST", "/auth/register", {
    body: { email, password: PASSWORD, acceptTerms: true },
    expect: 201
  });
  const token = registered.data.accessToken;
  assert(token && registered.data.refreshToken, "register returns tokens");
  assert(registered.data.user.profileComplete === false, "new user profile is incomplete");

  await call("PUT", "/profile", {
    token,
    body: { firstName, birthdate: birthdate(age), gender, bio: `Bonjour, je suis ${firstName}.`, city: "Lyon", interestIds: [] },
    expect: 200
  });
  await call("PUT", "/preferences", { token, body: { interestedIn, minAge: 18, maxAge: 99, maxDistanceKm: 100 }, expect: 200 });
  await call("PUT", "/profile/location", { token, body: { latitude: 45.764, longitude: 4.8357 }, expect: 204 });

  const form = new FormData();
  form.append("photo", new Blob([makePng(400, 500, seed)], { type: "image/png" }), "photo.png");
  const photo = await call("POST", "/profile/photos", { token, form, expect: 201 });
  assert(photo.data.url && photo.data.position === 0, "photo uploaded as main photo");

  const media = await fetch(photo.data.url);
  assert(media.status === 200, `signed media URL is reachable (got ${media.status})`);
  assert((media.headers.get("content-type") || "").startsWith("image/jpeg"), "uploads are re-encoded as JPEG");

  const me = await call("GET", "/me", { token, expect: 200 });
  assert(me.data.profileComplete === true, "profile complete after photo");
  return { email, token, refreshToken: registered.data.refreshToken, id: me.data.id, firstName };
}

async function main() {
  console.log(`Meetsme API smoke test against ${API}`);
  await call("GET", "/health", { expect: 200 });
  log("health ok");

  const alice = await createUser("alice", { firstName: "Alice", gender: "woman", interestedIn: ["man"], age: 29, seed: 0 });
  const bruno = await createUser("bruno", { firstName: "Bruno", gender: "man", interestedIn: ["woman"], age: 31, seed: 1 });
  log("two users registered with profile, preferences, location and photo");

  const unauth = await call("GET", "/discovery");
  assert(unauth.status === 401, "discovery requires auth");

  const discoverA = await call("GET", "/discovery?limit=50", { token: alice.token, expect: 200 });
  const brunoCard = discoverA.data.profiles.find((profile) => profile.userId === bruno.id);
  assert(brunoCard, "alice discovers bruno");
  assert(brunoCard.distanceKm === null || brunoCard.distanceKm >= 1, "distance is approximate");
  assert(!("latitude" in brunoCard) && !("email" in brunoCard), "no private fields leak");
  log("alice discovers bruno");

  const first = await call("POST", "/swipes", { token: alice.token, body: { targetUserId: bruno.id, action: "like" }, expect: 200 });
  assert(first.data.matched === false, "first like is not a match");
  await call("POST", "/swipes", { token: alice.token, body: { targetUserId: bruno.id, action: "like" }, expect: 409 });
  log("alice likes bruno (duplicate rejected)");

  const likes = await call("GET", "/likes/received", { token: bruno.token, expect: 200 });
  assert(likes.data.profiles.some((profile) => profile.userId === alice.id), "bruno sees alice in likes received");
  const badges = await call("GET", "/me/badges", { token: bruno.token, expect: 200 });
  assert(badges.data.likesReceived >= 1, "likes badge");
  log("bruno sees alice's like for free");

  const match = await call("POST", "/swipes", { token: bruno.token, body: { targetUserId: alice.id, action: "like" }, expect: 200 });
  assert(match.data.matched === true && match.data.conversation, "mutual like creates a match");
  const conversationId = match.data.conversation.id;
  log("bruno likes back -> match");

  const discoverAgain = await call("GET", "/discovery?limit=50", { token: alice.token, expect: 200 });
  assert(!discoverAgain.data.profiles.some((profile) => profile.userId === bruno.id), "swiped profiles never reappear");

  const conversationsA = await call("GET", "/conversations", { token: alice.token, expect: 200 });
  assert(conversationsA.data.conversations.some((conversation) => conversation.id === conversationId), "alice has the conversation");

  const sent = await call("POST", `/conversations/${conversationId}/messages`, { token: bruno.token, body: { body: "Salut Alice !" }, expect: 201 });
  assert(sent.data.body === "Salut Alice !", "message stored");
  await call("POST", `/conversations/${conversationId}/messages`, { token: bruno.token, body: { body: "   " }, expect: 400 });
  log("bruno sends a message");

  const unread = await call("GET", "/conversations", { token: alice.token, expect: 200 });
  const summary = unread.data.conversations.find((conversation) => conversation.id === conversationId);
  assert(summary.unreadCount === 1, `alice has 1 unread (got ${summary.unreadCount})`);
  const messages = await call("GET", `/conversations/${conversationId}/messages`, { token: alice.token, expect: 200 });
  assert(messages.data.messages[0].body === "Salut Alice !", "alice reads the message");
  await call("POST", `/conversations/${conversationId}/read`, { token: alice.token, expect: 204 });
  const read = await call("GET", `/conversations/${conversationId}/messages`, { token: bruno.token, expect: 200 });
  assert(read.data.otherLastReadAt, "bruno sees the read receipt");
  log("alice reads, bruno sees read receipt");

  const intruder = await createUser("eve", { firstName: "Eve", gender: "woman", interestedIn: ["man"], age: 26, seed: 2 });
  await call("GET", `/conversations/${conversationId}/messages`, { token: intruder.token, expect: 404 });
  await call("POST", `/conversations/${conversationId}/messages`, { token: intruder.token, body: { body: "hack" }, expect: 404 });
  log("a third user cannot read or write the conversation");

  const notifications = await call("GET", "/notifications", { token: alice.token, expect: 200 });
  assert(notifications.data.notifications.some((notification) => notification.type === "match"), "match notification");
  await call("POST", "/notifications/read-all", { token: alice.token, expect: 204 });
  log("notifications delivered and marked read");

  await call("POST", "/reports", { token: intruder.token, body: { userId: bruno.id, reason: "spam", details: "test" }, expect: 201 });
  const blocks = await call("GET", "/blocks", { token: intruder.token, expect: 200 });
  assert(blocks.data.blocks.some((block) => block.userId === bruno.id), "report also blocks");
  await call("POST", "/blocks", { token: alice.token, body: { userId: bruno.id }, expect: 204 });
  await call("GET", `/conversations/${conversationId}/messages`, { token: bruno.token, expect: 404 });
  log("report + block remove access to the conversation");

  for (const user of [alice, bruno, intruder]) {
    const wrong = await call("DELETE", "/me", { token: user.token, body: { password: "wrong-password-1" } });
    assert([400, 401, 403].includes(wrong.status), `wrong password refuses deletion (got ${wrong.status})`);
    await call("DELETE", "/me", { token: user.token, body: { password: PASSWORD }, expect: 204 });
    await call("POST", "/auth/login", { body: { email: user.email, password: PASSWORD }, expect: 401 });
  }
  log("accounts deleted, login no longer possible");

  console.log("\nAll API smoke checks passed.");
}

main().catch((error) => {
  console.error(`\nSmoke test failed: ${error.message}`);
  process.exit(1);
});
