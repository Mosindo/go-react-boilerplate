// API-level critical path: register -> profile -> discovery -> like -> match
// -> chat -> read -> notifications -> block. Usage: npm run e2e:smoke
const { API_URL, assert, expectStatus, register, onboard, randomSpot } = require("../e2e/support/api");

async function main() {
  console.log(`[smoke] API ${API_URL}`);
  await expectStatus(200, "/health");

  const spot = randomSpot();
  const alice = await register("smoke_alice");
  const bruno = await register("smoke_bruno");
  await onboard(alice, { firstName: "Alice", gender: "woman", interestedIn: ["man"], age: 29, ...spot, seed: 1 });
  await onboard(bruno, {
    firstName: "Bruno",
    gender: "man",
    interestedIn: ["woman"],
    age: 31,
    latitude: spot.latitude + 0.01,
    longitude: spot.longitude,
    seed: 2
  });
  console.log("[smoke] two profiles onboarded");

  const { candidates } = await expectStatus(200, "/discovery/candidates", { token: alice.token });
  assert(
    candidates.some((c) => c.userId === bruno.id),
    "Bruno should be suggested to Alice"
  );
  assert(!JSON.stringify(candidates).includes("latitude"), "coordinates must never leak");

  const first = await expectStatus(200, "/swipes", {
    method: "POST",
    token: alice.token,
    body: { targetUserId: bruno.id, action: "like" }
  });
  assert(!first.matched, "a single like must not match");
  const second = await expectStatus(200, "/swipes", {
    method: "POST",
    token: bruno.token,
    body: { targetUserId: alice.id, action: "like" }
  });
  assert(second.matched && second.match.conversationId, "reciprocal like must match");
  const conversationId = second.match.conversationId;
  console.log("[smoke] match created");

  await expectStatus(201, `/conversations/${conversationId}/messages`, {
    method: "POST",
    token: bruno.token,
    body: { body: "Salut Alice !" }
  });
  const list = await expectStatus(200, "/conversations", { token: alice.token });
  assert(list.conversations[0].unreadCount === 1, "Alice should have one unread message");
  const page = await expectStatus(200, `/conversations/${conversationId}/messages`, { token: alice.token });
  assert(page.messages[0].body === "Salut Alice !", "message should be readable by Alice");
  await expectStatus(204, `/conversations/${conversationId}/read`, { method: "POST", token: alice.token });
  console.log("[smoke] chat send/read ok");

  const notifs = await expectStatus(200, "/notifications", { token: alice.token });
  assert(
    notifs.notifications.some((n) => n.type === "match"),
    "Alice should have a match notification"
  );
  await expectStatus(204, "/notifications/read-all", { method: "POST", token: alice.token });

  await expectStatus(204, "/blocks", { method: "POST", token: alice.token, body: { userId: bruno.id } });
  await expectStatus(404, `/conversations/${conversationId}/messages`, { token: bruno.token });
  console.log("[smoke] block ok");

  for (const u of [alice, bruno]) {
    await expectStatus(204, "/me", { method: "DELETE", token: u.token, body: { password: "Password123" } });
  }
  console.log("[smoke] PASS");
}

main().catch((error) => {
  console.error(`[smoke] FAIL: ${error.message}`);
  process.exit(1);
});
