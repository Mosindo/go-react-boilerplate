// API smoke test of the critical dating flow against a running API:
// register -> profile -> photo -> discover -> like -> match -> chat -> realtime -> notifications -> block -> delete.
// Usage: E2E_API_URL=http://localhost:18080 npm run e2e:api
import { API_URL, assert, createMember, expectStatus, request } from "./lib/e2e-helpers.mjs";

const lat = 43 + Math.random(); // isolated area for this run
const lon = 5 + Math.random();

async function main() {
  console.log(`[api-smoke] ${API_URL}`);
  await expectStatus(request("/health"), 200, "health");

  const ana = await createMember({
    prefix: "ana",
    firstName: "Ana",
    gender: "woman",
    interestedIn: ["man"],
    latitude: lat,
    longitude: lon
  });
  const ben = await createMember({
    prefix: "ben",
    firstName: "Ben",
    gender: "man",
    interestedIn: ["woman"],
    latitude: lat + 0.02,
    longitude: lon
  });
  console.log("[api-smoke] members onboarded");

  const deck = await expectStatus(request("/discover", { token: ana.token }), 200, "discover");
  assert(
    deck.profiles.some((p) => p.userId === ben.id),
    "Ana discovers Ben"
  );
  assert(!JSON.stringify(deck).includes("latitude"), "no coordinates leak");

  const first = await expectStatus(
    request("/swipes", { method: "POST", token: ana.token, body: { targetUserId: ben.id, action: "like" } }),
    200,
    "like"
  );
  assert(first.matched === false, "one-sided like does not match");
  await expectStatus(
    request("/swipes", { method: "POST", token: ana.token, body: { targetUserId: ben.id, action: "like" } }),
    409,
    "duplicate like"
  );
  const second = await expectStatus(
    request("/swipes", { method: "POST", token: ben.token, body: { targetUserId: ana.id, action: "like" } }),
    200,
    "like back"
  );
  assert(second.matched && second.match.conversationId, "mutual like matches");
  const conversationId = second.match.conversationId;
  console.log("[api-smoke] match created");

  let realtimeMessage = null;
  if (typeof WebSocket !== "undefined") {
    const ws = new WebSocket(API_URL.replace(/^http/, "ws") + "/ws");
    realtimeMessage = new Promise((resolve, reject) => {
      const timer = setTimeout(() => reject(new Error("no realtime event")), 5000);
      ws.onopen = () => ws.send(JSON.stringify({ type: "auth", token: ana.token }));
      ws.onmessage = (ev) => {
        const event = JSON.parse(String(ev.data));
        if (event.type === "ready") ready();
        if (event.type === "message") {
          clearTimeout(timer);
          ws.close();
          resolve(event.message);
        }
      };
    });
    let ready;
    await new Promise((r) => (ready = r));
  }

  await expectStatus(
    request(`/conversations/${conversationId}/messages`, { method: "POST", token: ben.token, body: { content: "Salut Ana !" } }),
    201,
    "send"
  );
  if (realtimeMessage) {
    const msg = await realtimeMessage;
    assert(msg.content === "Salut Ana !", "realtime delivery");
    console.log("[api-smoke] realtime message received");
  }

  const convs = await expectStatus(request("/conversations", { token: ana.token }), 200, "conversations");
  assert(convs.conversations[0]?.unreadCount === 1, "unread count");
  await expectStatus(request(`/conversations/${conversationId}/read`, { method: "POST", token: ana.token }), 200, "read");
  const notifs = await expectStatus(request("/notifications", { token: ben.token }), 200, "notifications");
  assert(
    notifs.notifications.some((n) => n.type === "match"),
    "match notification"
  );

  const intruder = await createMember({
    prefix: "eve",
    firstName: "Eve",
    gender: "woman",
    interestedIn: ["man"],
    latitude: lat,
    longitude: lon
  });
  await expectStatus(request(`/conversations/${conversationId}/messages`, { token: intruder.token }), 404, "outsider cannot read");

  await expectStatus(request("/blocks", { method: "POST", token: ana.token, body: { userId: ben.id } }), 204, "block");
  await expectStatus(request(`/conversations/${conversationId}/messages`, { token: ben.token }), 404, "blocked conversation");
  await expectStatus(
    request("/reports", { method: "POST", token: intruder.token, body: { userId: ben.id, reason: "spam" } }),
    201,
    "report"
  );

  for (const m of [ana, ben, intruder]) {
    await expectStatus(request("/me", { method: "DELETE", token: m.token, body: { password: "Password123" } }), 204, "delete account");
  }
  console.log("[api-smoke] OK");
}

main().catch((err) => {
  console.error(`[api-smoke] FAILED: ${err.message}`);
  process.exit(1);
});
