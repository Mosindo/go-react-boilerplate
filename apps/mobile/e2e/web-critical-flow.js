// Browser E2E of the critical journey on the web build of the app:
// register -> onboarding (profile, photo upload, location, preferences)
// -> discover -> like -> match -> realtime chat -> read receipt -> notifications.
//
// Requires: API running with ALLOWED_ORIGINS=<app url>, the web build served
// (npx expo export --platform web), and Playwright with Chromium available.
//   E2E_APP_URL=http://localhost:8081 E2E_API_URL=http://localhost:18080 node e2e/web-critical-flow.js
const path = require("path");
const fs = require("fs");
const { chromium } = require("playwright");
const { png } = require("../scripts/lib/png");

const APP = process.env.E2E_APP_URL || "http://localhost:8081";
const API = (process.env.E2E_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const SHOTS = process.env.E2E_SCREENSHOTS || "";
const PASSWORD = "Password123";
const PARIS = { latitude: 48.8566, longitude: 2.3522 };

async function call(route, { method = "GET", body, token, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${route}`, { method, headers, body: form ?? (body !== undefined ? JSON.stringify(body) : undefined) });
  const text = await res.text();
  return { status: res.status, payload: text ? JSON.parse(text) : null };
}

function expect(condition, message) {
  if (!condition) throw new Error(message);
}

async function shot(page, name) {
  if (!SHOTS) return;
  fs.mkdirSync(SHOTS, { recursive: true });
  await page.screenshot({ path: path.join(SHOTS, `${name}.png`) });
}

/** Creates the counterpart through the API: a complete, discoverable member. */
async function createCounterpart(firstName) {
  const email = `e2e-lea-${Date.now()}@example.org`;
  const reg = await call("/auth/register", { method: "POST", body: { email, password: PASSWORD } });
  expect(reg.status === 201, `counterpart register: ${reg.status}`);
  const token = reg.payload.accessToken;
  await call("/me/profile", {
    method: "PUT",
    token,
    body: { firstName, birthdate: "1995-02-14", gender: "woman", bio: "Randonnées et cafés.", interests: ["hiking", "coffee"] }
  });
  const form = new FormData();
  form.append("photo", new Blob([png(90, 360, 480)], { type: "image/png" }), "lea.png");
  expect((await call("/me/photos", { method: "POST", token, form })).status === 201, "counterpart photo");
  await call("/me/location", { method: "PUT", token, body: { latitude: PARIS.latitude + 0.01, longitude: PARIS.longitude } });
  const prefs = await call("/me/preferences", { method: "PUT", token, body: { interestedIn: ["man"], ageMin: 18, ageMax: 60, maxDistanceKm: 30 } });
  expect(prefs.payload.completion.isComplete, "counterpart incomplete");
  return { token, id: reg.payload.user.id };
}

async function main() {
  // A unique first name keeps the run independent from leftover data.
  const leaName = `Léa${Array.from({ length: 4 }, () => String.fromCharCode(97 + Math.floor(Math.random() * 26))).join("")}`;
  const lea = await createCounterpart(leaName);
  const marcName = `Marc${leaName.slice(3)}`;
  const browser = await chromium.launch(process.env.PLAYWRIGHT_CHROMIUM_PATH ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH } : {});
  const context = await browser.newContext({ viewport: { width: 400, height: 860 }, geolocation: PARIS, permissions: ["geolocation"], locale: "fr-FR" });
  const page = await context.newPage();
  page.setDefaultTimeout(15000);
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));

  try {
    // 1. Register
    await page.goto(APP);
    await page.getByTestId("welcome-register").click();
    const email = `e2e-marc-${Date.now()}@example.org`;
    await page.getByTestId("register-email").fill(email);
    await page.getByTestId("register-password").fill(PASSWORD);
    await page.getByTestId("register-consent").click();
    await page.getByTestId("register-submit").click();

    // 2. Onboarding
    await page.getByTestId("onboarding-firstname").fill(marcName);
    await page.getByTestId("birth-day").fill("12");
    await page.getByTestId("birth-month").fill("05");
    await page.getByTestId("birth-year").fill("1993");
    await page.getByTestId("gender-man").click();
    await page.getByTestId("onboarding-next").click();
    await page.getByTestId("profile-bio").fill("Amateur de randonnée et de bons restos.");
    await page.getByTestId("onboarding-next").click();
    await page.getByTestId("interest-hiking").click();
    await page.getByTestId("onboarding-next").click();

    await page.getByText("Tes photos").waitFor();
    const [chooser] = await Promise.all([page.waitForEvent("filechooser"), page.getByTestId("photo-add").click()]);
    await chooser.setFiles({ name: "marc.png", mimeType: "image/png", buffer: png(10, 480, 640) });
    await page.getByText("Principale").waitFor();
    await shot(page, "01-onboarding-photos");
    await page.getByTestId("onboarding-next").click();

    await page.getByText("Autour de toi").waitFor();
    await page.getByTestId("onboarding-next").click(); // "Utiliser ma position" -> advances on success

    await page.getByText("Qui veux-tu rencontrer ?").waitFor();
    await page.getByTestId("onboarding-next").click(); // "Commencer"

    // 3. Discover: Léa is shown; she likes Marc first (via API)
    await page.getByTestId("discover-card").waitFor();
    // Pass anyone shown before our counterpart (e.g. other test members).
    for (let i = 0; i < 20; i++) {
      const top = page.getByTestId("discover-card");
      if (await top.getByText(leaName, { exact: true }).count()) break;
      await page.getByTestId("discover-pass").click();
      await page.waitForTimeout(400);
    }
    await page.getByTestId("discover-card").getByText(leaName, { exact: true }).waitFor();
    await shot(page, "02-discover");
    const leaView = await call("/discovery?limit=20", { token: lea.token });
    const marc = leaView.payload.profiles.find((p) => p.firstName === marcName);
    expect(marc, "Léa should discover Marc");
    expect((await call("/swipes", { method: "POST", token: lea.token, body: { targetUserId: marc.id, action: "like" } })).status === 200, "Léa like");

    // 4. Like -> match
    await page.getByTestId("discover-like").click();
    await page.getByText("C'est réciproque !").waitFor();
    expect((await page.getByText(/Nouveau match avec/).count()) === 0, "own match must not also raise a realtime toast");
    await shot(page, "03-match");
    await page.getByTestId("match-message").click();
    await page.getByTestId("chat-input").waitFor();
    await page.waitForTimeout(800);
    expect(!(await page.getByText("C'est réciproque !").isVisible()), "match modal must be dismissed after opening the chat");

    // 5. Chat: send, receive in real time, read receipt
    await page.getByTestId("chat-input").fill("Bonjour Léa ! Une rando ce week-end ?");
    await page.getByTestId("chat-send").click();
    await page.getByText("Bonjour Léa ! Une rando ce week-end ?").waitFor();
    // The bubble is optimistic; wait for the server acknowledgement.
    await page.getByText("Envoyé", { exact: true }).waitFor();
    const convs = await call("/conversations", { token: lea.token });
    const conversationId = convs.payload.conversations[0].id;
    const msgs = await call(`/conversations/${conversationId}/messages`, { token: lea.token });
    expect(msgs.payload.messages[0].body === "Bonjour Léa ! Une rando ce week-end ?", "Léa should receive Marc's message");
    await call(`/conversations/${conversationId}/read`, { method: "POST", token: lea.token });
    await page.getByText("Lu", { exact: true }).waitFor();
    await call(`/conversations/${conversationId}/messages`, { method: "POST", token: lea.token, body: { body: "Avec plaisir, Marc !" } });
    await page.getByText("Avec plaisir, Marc !").waitFor({ timeout: 10000 });
    await shot(page, "04-conversation");

    // 6. The matched profile must not come back in Discover
    expect((await page.getByTestId("discover-card").getByText(leaName, { exact: true }).count()) === 0, "matched profile reappeared in discover");

    // 7. Matches list and notifications
    await page.getByLabel("Retour").first().click();
    await page.getByTestId("tab-matches").click();
    await page.getByTestId("conversation-row").first().waitFor();
    await page.getByTestId("tab-activity").click();
    await page.getByText("C'est un match !").first().waitFor();
    await shot(page, "05-activity");

    expect(errors.length === 0, `page errors: ${errors.join(" | ")}`);
    console.log("[e2e] OK: register -> onboarding -> discover -> like -> match -> realtime chat -> read receipt -> notifications");
  } catch (error) {
    await shot(page, "failure");
    throw error;
  } finally {
    await browser.close();
  }
}

main().catch((error) => {
  console.error(`[e2e] FAILED: ${error.message}`);
  process.exit(1);
});
