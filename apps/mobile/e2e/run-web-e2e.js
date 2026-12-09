// Browser end-to-end test of the critical journey on the web build:
//   inscription → création du profil → découverte → like → match → conversation
// plus realtime delivery, read receipts, notifications and account deletion.
//
// Prerequisites: API running (API_URL) with ALLOWED_ORIGINS including WEB_URL,
// and the web export served at WEB_URL (see README "Tests").
//   WEB_URL=http://localhost:8099 API_URL=http://localhost:18080 npm run e2e:web
const fs = require("fs");
const path = require("path");
const { chromium } = require("playwright");

const WEB = (process.env.WEB_URL || "http://localhost:8099").replace(/\/+$/, "");
const API = (process.env.API_URL || "http://localhost:18080").replace(/\/+$/, "");
const SHOTS = process.env.SCREENSHOT_DIR || "";
const PASSWORD = "Password123";
const PHOTO_PATH = path.join(__dirname, "fixtures", "photo.jpg");

function assert(condition, message) {
  if (!condition) throw new Error(message);
}

async function api(method, route, { token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${route}`, {
    method,
    headers,
    body: form ?? (body === undefined ? undefined : JSON.stringify(body))
  });
  const text = await res.text();
  if (!res.ok) throw new Error(`${method} ${route} → ${res.status} ${text}`);
  return text ? JSON.parse(text) : null;
}

/** A second member created through the API, who will like the UI user. */
async function createPartner() {
  const email = `e2e.partner.${Date.now()}@e2e.test`;
  const session = await api("POST", "/auth/register", { body: { email, password: PASSWORD } });
  const token = session.accessToken;
  await api("PUT", "/profile", {
    token,
    body: { firstName: "Gabriel", birthdate: "1992-08-20", gender: "man", bio: "Partenaire E2E", interests: ["music", "travel"] }
  });
  await api("PUT", "/profile/preferences", {
    token,
    body: { interestedIn: ["woman"], ageMin: 18, ageMax: 99, maxDistanceKm: 500, isDiscoverable: true, showDistance: true }
  });
  const form = new FormData();
  form.append("photo", new Blob([fs.readFileSync(PHOTO_PATH)], { type: "image/jpeg" }), "photo.jpg");
  await api("POST", "/photos", { token, form });
  return { id: session.user.id, token };
}

async function shot(page, name) {
  if (SHOTS) {
    fs.mkdirSync(SHOTS, { recursive: true });
    await page.screenshot({ path: path.join(SHOTS, `${name}.png`) });
  }
}

async function main() {
  const browser = await chromium.launch();
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, locale: "fr-FR" });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const media = { ok: 0, failed: [] };
  page.on("response", (res) => {
    if (res.url().includes("/media/photos/")) {
      if (res.status() === 200) media.ok += 1;
      else media.failed.push(`${res.status()} ${res.url()}`);
    }
  });
  const byId = (id) => page.getByTestId(id);
  const email = `e2e.ui.${Date.now()}@e2e.test`;

  try {
    // 1. Inscription
    await page.goto(WEB);
    await byId("welcome-register").click();
    await byId("register-email").fill(email);
    await byId("register-password").fill(PASSWORD);
    await byId("register-adult").click();
    await shot(page, "01-register");
    await byId("register-submit").click();

    // 2. Création du profil (onboarding)
    await byId("onboarding-step-0").waitFor();
    await byId("onboarding-firstname").fill("Juliette");
    await byId("onboarding-day").fill("14");
    await byId("onboarding-month").fill("02");
    await byId("onboarding-year").fill("1995");
    await byId("onboarding-next").click();
    await byId("onboarding-step-1").waitFor();
    await byId("gender-woman").click();
    await byId("seeking-man").click();
    await shot(page, "02-onboarding-preferences");
    await byId("onboarding-next").click();
    await byId("onboarding-step-2").waitFor();
    const [chooser] = await Promise.all([page.waitForEvent("filechooser"), byId("photo-add").click()]);
    await chooser.setFiles(PHOTO_PATH);
    await byId("photo-slot-0").waitFor({ timeout: 20_000 });
    await shot(page, "03-onboarding-photos");
    await byId("onboarding-next").click();
    await byId("onboarding-step-3").waitFor();
    await byId("onboarding-bio").fill("Amatrice de cinéma et de longues balades.");
    await byId("interest-music").click();
    await byId("onboarding-next").click();
    await byId("onboarding-step-4").waitFor();
    await byId("onboarding-skip-location").click();

    // 3. Découverte: a partner who already likes us must appear.
    await byId("discover-screen").waitFor();
    const me = await page.evaluate(() => JSON.parse(window.sessionStorage.getItem("lueur.session.v1")));
    const myId = (await api("GET", "/me", { token: me.accessToken })).id;
    const partner = await createPartner();
    await api("POST", `/discovery/${myId}/like`, { token: partner.token });
    await page.reload();
    await byId("discover-screen").waitFor();

    // 4. Like → Match (pass anyone else until the partner's card is on top).
    let matched = false;
    for (let i = 0; i < 40 && !matched; i++) {
      const card = page.locator('[data-testid^="card-"]').first();
      await card.waitFor({ timeout: 15_000 });
      const testId = await card.getAttribute("data-testid");
      if (testId === `card-${partner.id}`) {
        await shot(page, "04-discover-card");
        await byId("discover-like").click();
        await byId("match-modal").waitFor();
        matched = true;
      } else {
        await byId("discover-pass").click();
        await page.waitForTimeout(350);
      }
    }
    assert(matched, "the partner's card never reached the top of the deck");
    await page.waitForTimeout(800);
    await shot(page, "05-match");

    // 5. Conversation
    await byId("match-send-message").click();
    await byId("chat-screen").waitFor();
    await byId("chat-input").fill("Salut Gabriel ! Ravie de ce match.");
    await byId("chat-send").click();
    await byId("message-mine").first().waitFor();
    const conversations = await api("GET", "/conversations", { token: partner.token });
    const conversationId = conversations.conversations[0].id;

    // Realtime: the partner's reply appears without reloading.
    await api("POST", `/conversations/${conversationId}/messages`, {
      token: partner.token,
      body: { body: "Avec plaisir, un café ?" }
    });
    await page.getByText("Avec plaisir, un café ?").waitFor({ timeout: 10_000 });
    // Read receipt: the partner reads, our last message turns "Lu".
    await byId("chat-input").fill("Avec grand plaisir !");
    await byId("chat-send").click();
    await page.waitForTimeout(500);
    await api("POST", `/conversations/${conversationId}/read`, { token: partner.token });
    await page.getByText("Lu", { exact: true }).waitFor({ timeout: 10_000 });
    await shot(page, "06-chat");

    // 6. Notifications
    await page.getByRole("button", { name: "Retour" }).click();
    await byId("tab-activity").click();
    await byId("notifications-screen").waitFor();
    await byId("notification-match").first().waitFor();
    await shot(page, "07-activity");

    // 7. Matches list shows the conversation
    await byId("tab-matches").click();
    await byId(`conversation-${partner.id}`).waitFor();
    await shot(page, "08-matches");

    // 8. Account deletion
    await byId("tab-me").click();
    await byId("me-screen").waitFor();
    await shot(page, "09-me");
    await byId("me-settings").click();
    await byId("settings-delete").click();
    await byId("delete-account-password").fill(PASSWORD);
    await byId("delete-account-submit").click();
    await byId("confirm-dialog-confirm").click();
    await byId("welcome-register").waitFor({ timeout: 15_000 });
    await shot(page, "10-deleted");

    const login = await fetch(`${API}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, password: PASSWORD })
    });
    assert(login.status === 401, "deleted account must not be able to log in");
    await api("DELETE", "/me", { token: partner.token, body: { password: PASSWORD } });

    assert(media.ok > 0 && media.failed.length === 0, `photos must load (ok=${media.ok}, failed=${media.failed.join(", ")})`);
    assert(errors.length === 0, `page errors: ${errors.join(" | ")}`);
    console.log(
      "Web E2E passed: register → onboarding → discovery → like → match → chat (realtime, read receipt) → notifications → delete account."
    );
  } catch (error) {
    await shot(page, "zz-failure");
    console.error(error);
    if (errors.length) console.error("Page errors:", errors);
    process.exitCode = 1;
  } finally {
    await browser.close();
  }
}

main();
