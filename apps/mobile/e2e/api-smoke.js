/*
 * API smoke test of the critical journey against a running API:
 *   register -> profile -> photo -> discovery -> like -> match -> chat -> read
 *   -> notifications -> block -> account deletion.
 * Usage: E2E_API_URL=http://localhost:18080 node e2e/api-smoke.js
 */
const { API_URL, api, assert, createMember, expectStatus, randomName } = require("./helpers");

async function main() {
  console.log(`[api-smoke] ${API_URL}`);
  await expectStatus(api("/health"), 200, "health");

  const ana = await createMember({ firstName: randomName(), gender: "woman", interestedIn: ["man"] });
  const ben = await createMember({ firstName: randomName(), gender: "man", interestedIn: ["woman"], lat: 48.87, lon: 2.33 });

  const feed = await expectStatus(api("/discovery?limit=20", { token: ana.token }), 200, "discovery");
  assert(feed.profiles.some((p) => p.userId === ben.id), "ben should appear in ana's discovery");

  const first = await expectStatus(api("/swipes", { method: "POST", token: ana.token, body: { targetUserId: ben.id, action: "like" } }), 201, "ana likes ben");
  assert(!first.matched, "one-sided like must not match");
  const second = await expectStatus(api("/swipes", { method: "POST", token: ben.token, body: { targetUserId: ana.id, action: "like" } }), 201, "ben likes ana");
  assert(second.matched && second.match, "mutual like must match");
  const matchId = second.match.id;

  await expectStatus(api(`/matches/${matchId}/messages`, { method: "POST", token: ben.token, body: { body: "Bonjour !" } }), 201, "send");
  const page = await expectStatus(api(`/matches/${matchId}/messages`, { token: ana.token }), 200, "list messages");
  assert(page.messages[0].body === "Bonjour !", "message should be listed");
  await expectStatus(api(`/matches/${matchId}/read`, { method: "POST", token: ana.token }), 200, "read");

  const notifications = await expectStatus(api("/notifications", { token: ana.token }), 200, "notifications");
  assert(notifications.unreadCount >= 1, "ana should have notifications");

  await expectStatus(api("/blocks", { method: "POST", token: ana.token, body: { userId: ben.id } }), 204, "block");
  await expectStatus(api(`/matches/${matchId}/messages`, { token: ben.token }), 404, "conversation gone after block");

  for (const member of [ana, ben]) {
    await expectStatus(api("/me", { method: "DELETE", token: member.token, body: { password: "Password123" } }), 204, "delete account");
  }
  console.log("[api-smoke] OK");
}

main().catch((error) => {
  console.error(`[api-smoke] FAILED: ${error.message}`);
  process.exit(1);
});
