/*
 * API smoke test of the critical path against a running API:
 * register -> profile -> photo -> discovery -> like -> match -> chat -> read
 * -> block -> account deletion. Usage: E2E_API_URL=http://localhost:18080 npm run e2e:smoke
 */
const { api, expectStatus, createCompleteUser, deleteUser, API_URL } = require("../e2e/helpers.cjs");

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function main() {
  console.log(`[smoke] API ${API_URL}`);
  expectStatus(await api("/health"), 200, "health");
  const lat = -45 + Math.random() * 5;
  const lng = -150 + Math.random() * 5;
  let alice;
  let bob;
  try {
    alice = await createCompleteUser("smoke.alice", {
      firstName: "Alice",
      birthdate: "1995-04-12",
      gender: "woman",
      interestedIn: ["man"],
      latitude: lat,
      longitude: lng
    });
    bob = await createCompleteUser("smoke.bob", {
      firstName: "Bob",
      birthdate: "1993-08-30",
      gender: "man",
      interestedIn: ["woman"],
      latitude: lat + 0.02,
      longitude: lng
    });
    console.log("[smoke] users onboarded");

    const deck = expectStatus(await api("/discovery/candidates?limit=30", { token: alice.accessToken }), 200, "candidates");
    assert(
      deck.candidates.some((c) => c.userId === bob.user.id),
      "Bob should be in Alice's deck"
    );

    const first = expectStatus(
      await api("/discovery/swipes", { method: "POST", token: alice.accessToken, body: { targetUserId: bob.user.id, action: "like" } }),
      200,
      "alice likes bob"
    );
    assert(!first.matched, "one-sided like must not match");
    const second = expectStatus(
      await api("/discovery/swipes", { method: "POST", token: bob.accessToken, body: { targetUserId: alice.user.id, action: "like" } }),
      201,
      "bob likes alice"
    );
    assert(second.matched && second.match.id, "mutual like must match");
    const matchId = second.match.id;
    console.log("[smoke] matched");

    expectStatus(
      await api(`/matches/${matchId}/messages`, { method: "POST", token: alice.accessToken, body: { body: "Hi Bob!" } }),
      201,
      "send"
    );
    const list = expectStatus(await api("/matches", { token: bob.accessToken }), 200, "matches");
    assert(list.matches[0].unreadCount === 1, "Bob should have one unread message");
    expectStatus(await api(`/matches/${matchId}/read`, { method: "POST", token: bob.accessToken }), 200, "read");
    const page = expectStatus(await api(`/matches/${matchId}/messages`, { token: alice.accessToken }), 200, "messages");
    assert(page.messages.length === 1 && page.otherLastReadAt, "Alice should see her message as read");
    console.log("[smoke] chat ok");

    const notifs = expectStatus(await api("/notifications", { token: alice.accessToken }), 200, "notifications");
    assert(
      notifs.notifications.some((n) => n.type === "match"),
      "Alice should have a match notification"
    );

    expectStatus(await api("/blocks", { method: "POST", token: alice.accessToken, body: { userId: bob.user.id } }), 204, "block");
    expectStatus(await api(`/matches/${matchId}/messages`, { token: bob.accessToken }), 404, "blocked chat is closed");
    console.log("[smoke] block ok");
  } finally {
    await deleteUser(alice);
    await deleteUser(bob);
  }
  if (alice) {
    expectStatus(await api("/me", { token: alice.accessToken }), 401, "deleted account is gone");
  }
  console.log("[smoke] PASS");
}

main().catch((err) => {
  console.error(`[smoke] FAIL: ${err.message}`);
  process.exit(1);
});
