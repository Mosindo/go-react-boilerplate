/**
 * API smoke test of the critical journey against a running stack:
 * register -> profile -> photo -> discovery -> like -> match -> chat -> permissions -> cleanup.
 *
 *   E2E_API_URL=http://localhost:18080 npm run e2e:api
 */
const { API, api, assert, createMember, expectStatus } = require("./helpers");

async function main() {
  console.log(`[e2e:api] ${API}`);
  await expectStatus(api("/health"), 200, "health");

  // Random isolated area so repeated runs never see each other's members.
  const lat = -40 + Math.random() * 20;
  const lon = -170 + Math.random() * 20;
  const alice = await createMember({
    prefix: "alice",
    firstName: "Alice",
    gender: "woman",
    interestedIn: ["man"],
    lat,
    lon
  });
  const bob = await createMember({
    prefix: "bob",
    firstName: "Bob",
    gender: "man",
    interestedIn: ["woman"],
    lat: lat + 0.02,
    lon
  });
  const eve = await createMember({ prefix: "eve", firstName: "Eve", gender: "woman", interestedIn: ["man"], lat, lon });
  console.log("[e2e:api] members created");

  const discovery = await expectStatus(api("/discovery", { token: alice.token }), 200, "discovery");
  assert(
    discovery.profiles.some((p) => p.id === bob.id),
    "Alice should discover Bob"
  );
  assert(!JSON.stringify(discovery).includes("latitude"), "coordinates must never be exposed");

  const first = await expectStatus(
    api("/swipes", { method: "POST", token: alice.token, body: { targetUserId: bob.id, action: "like" } }),
    200,
    "like"
  );
  assert(!first.matched, "one-sided like must not match");
  await expectStatus(
    api("/swipes", { method: "POST", token: alice.token, body: { targetUserId: bob.id, action: "like" } }),
    409,
    "duplicate like"
  );
  const second = await expectStatus(
    api("/swipes", { method: "POST", token: bob.token, body: { targetUserId: alice.id, action: "like" } }),
    201,
    "match"
  );
  assert(second.matched && second.match.conversationId, "reciprocal like must create a match");
  const conversationId = second.match.conversationId;
  console.log("[e2e:api] match created");

  await expectStatus(
    api(`/conversations/${conversationId}/messages`, {
      method: "POST",
      token: alice.token,
      body: { body: "Salut Bob !" }
    }),
    201,
    "send"
  );
  const messages = await expectStatus(
    api(`/conversations/${conversationId}/messages`, { token: bob.token }),
    200,
    "read messages"
  );
  assert(messages.messages[0].body === "Salut Bob !", "Bob should read Alice's message");
  await expectStatus(api(`/conversations/${conversationId}/messages`, { token: eve.token }), 404, "outsider read");
  await expectStatus(
    api(`/conversations/${conversationId}/messages`, { method: "POST", token: eve.token, body: { body: "hack" } }),
    404,
    "outsider send"
  );
  await expectStatus(
    api(`/conversations/${conversationId}/read`, { method: "POST", token: bob.token }),
    200,
    "mark read"
  );
  const notifications = await expectStatus(api("/notifications", { token: bob.token }), 200, "notifications");
  assert(
    notifications.notifications.some((n) => n.type === "match"),
    "Bob should have a match notification"
  );
  console.log("[e2e:api] chat and permissions verified");

  await expectStatus(api("/blocks", { method: "POST", token: bob.token, body: { userId: alice.id } }), 204, "block");
  await expectStatus(
    api(`/conversations/${conversationId}/messages`, { token: alice.token }),
    404,
    "blocked conversation"
  );

  for (const member of [alice, bob, eve]) {
    await expectStatus(
      api("/me", { method: "DELETE", token: member.token, body: { password: "Password123" } }),
      204,
      "delete account"
    );
  }
  console.log("[e2e:api] OK");
}

main().catch((error) => {
  console.error(`[e2e:api] FAILED: ${error.message}`);
  process.exit(1);
});
