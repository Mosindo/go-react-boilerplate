// API smoke test of the critical journey against a running stack:
// register -> profile -> photo -> location -> preferences -> discover -> like -> match -> chat.
//
// Usage: EXPO_PUBLIC_API_URL=http://<host>:18080 npm run e2e:smoke
const { png } = require("./lib/png");

const API = (process.env.MOBILE_E2E_API_URL || process.env.EXPO_PUBLIC_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PASSWORD = "Password123";

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function call(path, { method = "GET", body, token, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${path}`, { method, headers, body: form ?? (body !== undefined ? JSON.stringify(body) : undefined) });
  const text = await res.text();
  let payload = null;
  try {
    payload = text ? JSON.parse(text) : null;
  } catch {
    payload = text;
  }
  return { status: res.status, payload };
}

async function member(name, gender, interestedIn) {
  const email = `smoke-${name.toLowerCase()}-${Date.now()}-${Math.floor(Math.random() * 1e6)}@example.org`;
  const reg = await call("/auth/register", { method: "POST", body: { email, password: PASSWORD } });
  assert(reg.status === 201, `register ${name}: ${reg.status} ${JSON.stringify(reg.payload)}`);
  const token = reg.payload.accessToken;
  const profile = await call("/me/profile", {
    method: "PUT",
    token,
    body: { firstName: name, birthdate: "1994-04-04", gender, bio: "Smoke test", interests: ["travel"] }
  });
  assert(profile.status === 200, `profile ${name}: ${profile.status}`);
  const form = new FormData();
  form.append("photo", new Blob([png(name.length * 31)], { type: "image/png" }), "photo.png");
  const photo = await call("/me/photos", { method: "POST", token, form });
  assert(photo.status === 201, `photo ${name}: ${photo.status} ${JSON.stringify(photo.payload)}`);
  const loc = await call("/me/location", { method: "PUT", token, body: { latitude: 43.6 + Math.random() / 100, longitude: 1.44 } });
  assert(loc.status === 200, `location ${name}: ${loc.status}`);
  const prefs = await call("/me/preferences", { method: "PUT", token, body: { interestedIn, ageMin: 18, ageMax: 99, maxDistanceKm: 20 } });
  assert(prefs.status === 200 && prefs.payload.completion.isComplete, `preferences ${name}: ${prefs.status}`);
  return { token, id: reg.payload.user.id };
}

async function main() {
  console.log(`[smoke] API ${API}`);
  const health = await call("/health");
  assert(health.status === 200, `health: ${health.status}`);

  const a = await member("Ada", "woman", ["man"]);
  const b = await member("Basile", "man", ["woman"]);

  const discover = await call("/discovery?limit=20", { token: a.token });
  assert(discover.status === 200 && discover.payload.profiles.some((p) => p.id === b.id), "Ada should discover Basile");

  const like1 = await call("/swipes", { method: "POST", token: a.token, body: { targetUserId: b.id, action: "like" } });
  assert(like1.status === 200 && like1.payload.matched === false, `first like: ${like1.status}`);
  const like2 = await call("/swipes", { method: "POST", token: b.token, body: { targetUserId: a.id, action: "like" } });
  assert(like2.status === 201 && like2.payload.matched === true, `mutual like: ${like2.status}`);
  const conversationId = like2.payload.match.conversationId;

  const send = await call(`/conversations/${conversationId}/messages`, { method: "POST", token: b.token, body: { body: "Bonjour Ada !" } });
  assert(send.status === 201, `send: ${send.status}`);
  const read = await call(`/conversations/${conversationId}/messages`, { token: a.token });
  assert(read.status === 200 && read.payload.messages[0].body === "Bonjour Ada !", "Ada should read the message");
  const notifications = await call("/notifications", { token: a.token });
  assert(notifications.status === 200 && notifications.payload.notifications.some((n) => n.type === "match"), "match notification expected");

  for (const m of [a, b]) {
    const del = await call("/me", { method: "DELETE", token: m.token, body: { password: PASSWORD } });
    assert(del.status === 204, `cleanup: ${del.status}`);
  }
  console.log("[smoke] OK: register, profile, photo, discovery, like, match, chat, notifications, deletion");
}

main().catch((error) => {
  console.error(`[smoke] FAILED: ${error.message}`);
  process.exit(1);
});
