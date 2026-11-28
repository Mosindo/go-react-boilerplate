// End-to-end API scenario against a running stack:
// register -> onboarding -> discovery -> like -> match -> chat -> read
// -> notifications -> block -> delete account.
import { api, assert, createMember, expectStatus, randomArea, API_URL } from "./lib.mjs";

async function main() {
  console.log(`[api-smoke] ${API_URL}`);
  await expectStatus(api("/health"), 200, "health");

  const area = randomArea();
  const alice = await createMember({ name: "Alice", gender: "woman", interestedIn: ["man"], ...area });
  const bob = await createMember({ name: "Bob", gender: "man", interestedIn: ["woman"], latitude: area.latitude + 0.03, longitude: area.longitude });
  console.log("[api-smoke] members onboarded");

  const discovery = await expectStatus(api("/discovery", { token: alice.token }), 200, "discovery");
  assert(
    discovery.profiles.some((p) => p.userId === bob.id),
    "Alice discovers Bob"
  );
  assert(!JSON.stringify(discovery).includes(bob.email), "discovery never leaks e-mails");

  const first = await expectStatus(
    api("/swipes", { method: "POST", token: bob.token, body: { targetUserId: alice.id, action: "like" } }),
    201,
    "Bob likes"
  );
  assert(first.matched === false, "single like is not a match");
  await expectStatus(api("/swipes", { method: "POST", token: bob.token, body: { targetUserId: alice.id, action: "like" } }), 409, "duplicate like");
  const second = await expectStatus(
    api("/swipes", { method: "POST", token: alice.token, body: { targetUserId: bob.id, action: "like" } }),
    201,
    "Alice likes"
  );
  assert(second.matched === true && second.match.user.id === bob.id, "mutual like creates the match");
  const conversationId = second.match.conversationId;
  console.log("[api-smoke] match created");

  await expectStatus(
    api(`/conversations/${conversationId}/messages`, { method: "POST", token: alice.token, body: { body: "Salut Bob !" } }),
    201,
    "send message"
  );
  const thread = await expectStatus(api(`/conversations/${conversationId}/messages`, { token: bob.token }), 200, "Bob reads");
  assert(thread.messages[0].body === "Salut Bob !", "Bob receives the message");
  const bobMatches = await expectStatus(api("/matches", { token: bob.token }), 200, "Bob matches");
  assert(bobMatches.matches[0].unreadCount === 1, "unread counter");
  await expectStatus(api(`/conversations/${conversationId}/read`, { method: "POST", token: bob.token }), 200, "mark read");
  const notifications = await expectStatus(api("/notifications", { token: bob.token }), 200, "notifications");
  assert(
    notifications.notifications.some((n) => n.type === "match"),
    "match notification"
  );
  console.log("[api-smoke] chat + notifications ok");

  const outsider = await createMember({ name: "Oscar", gender: "man", interestedIn: ["woman"], ...area });
  await expectStatus(api(`/conversations/${conversationId}/messages`, { token: outsider.token }), 404, "outsider cannot read");

  await expectStatus(api("/blocks", { method: "POST", token: bob.token, body: { userId: alice.id } }), 204, "block");
  await expectStatus(api(`/conversations/${conversationId}/messages`, { token: alice.token }), 404, "conversation gone after block");

  for (const member of [alice, bob, outsider]) {
    await expectStatus(api("/me", { method: "DELETE", token: member.token, body: { password: "Password123" } }), 204, `delete ${member.name}`);
  }
  await expectStatus(api("/me", { token: alice.token }), 401, "token revoked after deletion");
  console.log("[api-smoke] PASS");
}

main().catch((error) => {
  console.error(`[api-smoke] FAIL: ${error.message}`);
  process.exit(1);
});
