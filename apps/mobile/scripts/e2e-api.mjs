/* eslint-disable no-console */
// API smoke test of the critical journey against a running API:
// health -> register/login -> onboarding -> discover -> like -> match ->
// chat (with permission checks) -> notifications -> block.
// Usage: E2E_API_URL=http://localhost:18080 npm run e2e:api
import { API_URL, PASSWORD, createMember, expectStatus, randomLetters, request } from "./lib/fixtures.mjs";

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function main() {
  console.log(`[e2e-api] API: ${API_URL}`);
  expectStatus(await request("/health"), 200, "health");

  const suffix = randomLetters(5);
  const alice = await createMember({ prefix: "api_alice", firstName: `Alice ${suffix}`, gender: "woman", interestedIn: ["man"], latitude: 48.8566, longitude: 2.3522, color: [[212, 85, 58], [246, 193, 119]] });
  const bruno = await createMember({ prefix: "api_bruno", firstName: `Bruno ${suffix}`, gender: "man", interestedIn: ["woman"], latitude: 48.8606, longitude: 2.3376, color: [[46, 74, 98], [201, 123, 99]] });
  const outsider = await createMember({ prefix: "api_out", firstName: `Chloe ${suffix}`, gender: "woman", interestedIn: ["man"], latitude: 48.85, longitude: 2.35, color: [[60, 90, 76], [233, 184, 114]] });

  const login = expectStatus(await request("/auth/login", { method: "POST", body: { email: alice.email, password: PASSWORD } }), 200, "login");
  assert(login.user.id === alice.userId, "login returned another user");
  expectStatus(await request("/me", { token: alice.token }), 200, "me");

  const discover = expectStatus(await request("/discover?limit=30", { token: alice.token }), 200, "discover");
  assert(discover.profiles.some((p) => p.userId === bruno.userId), "Alice should discover Bruno");
  assert(!JSON.stringify(discover).includes("@hearth.test"), "discover must not leak emails");

  const like = expectStatus(await request("/likes", { method: "POST", token: alice.token, body: { userId: bruno.userId, action: "like" } }), 201, "like");
  assert(!like.matched, "single like must not match");
  const received = expectStatus(await request("/likes/received", { token: bruno.token }), 200, "likes received");
  assert(received.profiles.some((p) => p.userId === alice.userId), "Bruno should see Alice's like");

  const back = expectStatus(await request("/likes", { method: "POST", token: bruno.token, body: { userId: alice.userId, action: "like" } }), 201, "like back");
  assert(back.matched && back.match?.conversationId, "mutual like must match");
  const conversation = back.match.conversationId;

  expectStatus(await request(`/conversations/${conversation}/messages`, { method: "POST", token: alice.token, body: { content: "Salut !" } }), 201, "send");
  expectStatus(await request(`/conversations/${conversation}/messages`, { token: outsider.token }), 404, "outsider cannot read");
  const thread = expectStatus(await request(`/conversations/${conversation}/messages`, { token: bruno.token }), 200, "read thread");
  assert(thread.messages.length === 1 && thread.messages[0].content === "Salut !", "Bruno should read Alice's message");
  expectStatus(await request(`/conversations/${conversation}/read`, { method: "POST", token: bruno.token }), 200, "mark read");

  const notifications = expectStatus(await request("/notifications", { token: bruno.token }), 200, "notifications");
  assert(notifications.notifications.some((n) => n.type === "match.created"), "Bruno should have a match notification");

  expectStatus(await request("/blocks", { method: "POST", token: alice.token, body: { userId: bruno.userId } }), 204, "block");
  expectStatus(await request(`/conversations/${conversation}/messages`, { token: bruno.token }), 404, "conversation gone after block");

  for (const member of [alice, bruno, outsider]) {
    expectStatus(await request("/me", { method: "DELETE", token: member.token, body: { password: PASSWORD } }), 204, "cleanup");
  }
  console.log("[e2e-api] PASS");
}

main().catch((error) => {
  console.error("[e2e-api] FAIL", error.message);
  process.exit(1);
});
