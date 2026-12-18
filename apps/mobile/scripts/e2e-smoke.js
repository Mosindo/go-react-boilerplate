// API smoke test of the critical dating flow against a running API:
// register → profile → photo → discovery → like → match → chat → read → block → delete.
//   E2E_API_URL=http://localhost:18080 npm run e2e:smoke
const { API_BASE_URL, PASSWORD, api, assert, createMember, expectStatus, uniqueName } = require("../e2e/helpers");

async function main() {
  console.log(`[e2e-smoke] API: ${API_BASE_URL}`);
  await expectStatus(api("/health"), 200, "health");

  // A remote location keeps the scenario isolated from other data.
  const where = { latitude: -45.03 + Math.random() * 0.01, longitude: 168.66 };
  const alice = await createMember({ name: uniqueName("Alice"), gender: "woman", interestedIn: ["man"], ...where });
  const bruno = await createMember({ name: uniqueName("Bruno"), gender: "man", interestedIn: ["woman"], ...where });
  console.log("[e2e-smoke] members created");

  const discovery = await expectStatus(api("/discovery?limit=20", { token: alice.token }), 200, "discovery");
  assert(
    discovery.profiles.some((p) => p.userId === bruno.id),
    "alice should discover bruno"
  );
  assert(!JSON.stringify(discovery).includes("@"), "discovery must not leak emails");

  const first = await expectStatus(
    api("/swipes", { method: "POST", token: alice.token, body: { targetUserId: bruno.id, action: "like" } }),
    201,
    "alice likes"
  );
  assert(first.matched === false, "one-sided like must not match");
  await expectStatus(
    api("/swipes", { method: "POST", token: alice.token, body: { targetUserId: bruno.id, action: "like" } }),
    409,
    "duplicate like"
  );
  const second = await expectStatus(
    api("/swipes", { method: "POST", token: bruno.token, body: { targetUserId: alice.id, action: "like" } }),
    201,
    "bruno likes"
  );
  assert(second.matched === true, "mutual like must match");
  console.log("[e2e-smoke] match created");

  await expectStatus(
    api(`/chats/${bruno.id}/messages`, { method: "POST", token: alice.token, body: { content: "Salut !" } }),
    201,
    "send"
  );
  const chats = await expectStatus(api("/chats", { token: bruno.token }), 200, "chats");
  assert(chats.totalUnread === 1, `bruno should have 1 unread message, got ${chats.totalUnread}`);
  await expectStatus(api(`/chats/${alice.id}/read`, { method: "POST", token: bruno.token }), 200, "read");
  const thread = await expectStatus(api(`/chats/${bruno.id}/messages`, { token: alice.token }), 200, "thread");
  assert(thread.otherLastReadAt, "alice should see the read receipt");

  const notifs = await expectStatus(api("/notifications", { token: alice.token }), 200, "notifications");
  assert(
    notifs.notifications.some((n) => n.type === "match"),
    "alice should have a match notification"
  );
  console.log("[e2e-smoke] chat and notifications ok");

  await expectStatus(api("/blocks", { method: "POST", token: bruno.token, body: { userId: alice.id } }), 204, "block");
  await expectStatus(
    api(`/chats/${bruno.id}/messages`, { method: "POST", token: alice.token, body: { content: "?" } }),
    403,
    "blocked chat"
  );

  for (const m of [alice, bruno]) {
    await expectStatus(api("/me", { method: "DELETE", token: m.token, body: { password: PASSWORD } }), 204, `delete ${m.name}`);
  }
  await expectStatus(api("/me", { token: alice.token }), 401, "deleted session");
  console.log("[e2e-smoke] PASS");
}

main().catch((err) => {
  console.error(`[e2e-smoke] FAIL: ${err.message}`);
  process.exit(1);
});
