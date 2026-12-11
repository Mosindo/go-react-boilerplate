/*
 * API smoke test of the critical dating flow against a running API:
 * register -> profile -> photo -> location -> discovery -> like -> match -> chat -> notifications.
 * Usage: E2E_API_URL=http://localhost:18080 npm run e2e:smoke
 */
const { API_URL, assert, createMember, expectStatus, randomSpot } = require("../e2e/lib");

async function main() {
  console.log(`[e2e-smoke] API: ${API_URL}`);
  const health = await expectStatus(200, "GET", "/health");
  assert(health.status === "ok", "health check failed");

  const spot = randomSpot();
  const ana = await createMember({ firstName: "Ana", gender: "woman", interestedIn: ["man"], spot });
  const ben = await createMember({ firstName: "Ben", gender: "man", interestedIn: ["woman"], spot });

  const feed = await expectStatus(200, "GET", "/discovery?limit=30", { token: ben.token });
  assert(feed.profiles.some((p) => p.userId === ana.id), "Ana should be recommended to Ben");
  assert(!JSON.stringify(feed).includes(ana.email), "discovery must not leak emails");

  const first = await expectStatus(200, "POST", "/swipes", { token: ben.token, body: { targetUserId: ana.id, action: "like" } });
  assert(first.match === null, "a single like must not match");
  const second = await expectStatus(200, "POST", "/swipes", { token: ana.token, body: { targetUserId: ben.id, action: "like" } });
  assert(second.match && second.match.id, "mutual like must create a match");
  const matchId = second.match.id;

  await expectStatus(201, "POST", `/conversations/${matchId}/messages`, { token: ana.token, body: { body: "Bonjour Ben !" } });
  const messages = await expectStatus(200, "GET", `/conversations/${matchId}/messages`, { token: ben.token });
  assert(messages.messages.length === 1 && messages.messages[0].body === "Bonjour Ben !", "Ben should read Ana's message");
  await expectStatus(204, "POST", `/conversations/${matchId}/read`, { token: ben.token });

  const notifications = await expectStatus(200, "GET", "/notifications", { token: ben.token });
  assert(notifications.notifications.some((n) => n.type === "match"), "Ben should have a match notification");

  const intruder = await createMember({ firstName: "Eve", gender: "woman", interestedIn: ["man"], spot: randomSpot() });
  await expectStatus(404, "GET", `/conversations/${matchId}/messages`, { token: intruder.token });

  for (const member of [ana, ben, intruder]) {
    await expectStatus(204, "DELETE", "/me", { token: member.token, body: { password: "Password123" } });
  }
  console.log("[e2e-smoke] OK");
}

main().catch((error) => {
  console.error(`[e2e-smoke] FAILED: ${error.message}`);
  process.exit(1);
});
