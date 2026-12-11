/*
 * UI end-to-end test of the critical path on the web build (Playwright):
 * sign up -> onboarding (profile, interests, photo, preferences, location) -> discovery
 * -> like -> match -> conversation with a partner driven through the API.
 *
 * Requires a running API (E2E_API_URL) and the web build served at E2E_WEB_URL
 * (see README "Tests"). Screenshots are written to .e2e/.
 */
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { chromium } = require("playwright");
const { PASSWORD, assert, createMember, expectStatus, makePng, randomSpot, uniqueEmail } = require("./lib");

const WEB_URL = process.env.E2E_WEB_URL || "http://localhost:8081";
const OUT_DIR = path.join(__dirname, "..", ".e2e");

async function main() {
  fs.mkdirSync(OUT_DIR, { recursive: true });
  const photoPath = path.join(os.tmpdir(), `lueur-e2e-${Date.now()}.png`);
  fs.writeFileSync(photoPath, makePng(600, 800, 10));
  const spot = randomSpot();
  const email = uniqueEmail("ui");
  const firstName = "Zoé";

  const browser = await chromium.launch(process.env.PLAYWRIGHT_CHROMIUM_PATH ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH } : {});
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    geolocation: spot,
    permissions: ["geolocation"]
  });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  const shot = (name) => page.screenshot({ path: path.join(OUT_DIR, `${name}.png`) });
  let partner = null;

  try {
    // 1. Sign up
    await page.goto(WEB_URL);
    await page.getByTestId("welcome-register").click();
    await page.getByTestId("register-email").fill(email);
    await page.getByTestId("register-password").fill(PASSWORD);
    await page.getByTestId("register-confirm").fill(PASSWORD);
    await page.getByTestId("register-adult").click();
    await page.getByTestId("register-submit").click();

    // 2. Onboarding: basics
    await page.getByTestId("onboarding-screen").waitFor();
    await page.getByTestId("profile-first-name").fill(firstName);
    await page.getByTestId("profile-birth-day").fill("14");
    await page.getByTestId("profile-birth-month").fill("03");
    await page.getByTestId("profile-birth-year").fill("1995");
    await page.getByTestId("profile-gender-woman").click();
    await shot("01-onboarding-basics");
    await page.getByTestId("profile-submit").click();

    // About + interests
    await page.getByTestId("profile-bio").waitFor();
    await page.getByTestId("profile-bio").fill("Randonnées, cafés et bonnes playlists.");
    await page.getByTestId("interest-travel").click();
    await page.getByTestId("interest-music").click();
    await shot("02-onboarding-about");
    await page.getByTestId("profile-submit").click();

    // Photo upload through the system file chooser
    await page.getByTestId("photo-add").waitFor();
    const chooser = page.waitForEvent("filechooser");
    await page.getByTestId("photo-add").click();
    await (await chooser).setFiles(photoPath);
    await page.getByTestId("photo-slot-0").waitFor({ timeout: 20_000 });
    await shot("03-onboarding-photos");
    await page.getByTestId("photos-continue").click();

    // Preferences
    await page.getByTestId("pref-gender-woman").click();
    await page.getByTestId("pref-gender-nonbinary").click();
    await page.getByTestId("preferences-submit").click();

    // Location (browser geolocation is granted by the test context)
    await page.getByTestId("share-location").click();
    await page.getByTestId("discover-screen").waitFor({ timeout: 20_000 });
    await shot("04-discover-empty");

    // 3. A partner nearby likes Zoé (driven through the API).
    partner = await createMember({ firstName: "Malo", gender: "man", interestedIn: ["woman"], spot });
    const feed = await expectStatus(200, "GET", "/discovery?limit=30", { token: partner.token });
    const zoe = feed.profiles.find((p) => p.firstName === firstName);
    assert(zoe, "the new member should be discoverable by the partner");
    await expectStatus(200, "POST", "/swipes", { token: partner.token, body: { targetUserId: zoe.userId, action: "like" } });

    // 4. Zoé discovers Malo and likes back -> match
    await page.getByTestId("tab-matches").click();
    await page.getByTestId("tab-discover").click();
    await page.reload();
    await page.getByTestId("swipe-card").first().waitFor({ timeout: 20_000 });
    await shot("05-discover-card");
    await page.getByTestId("discover-like").click();
    await page.getByTestId("match-modal").waitFor({ timeout: 10_000 });
    await shot("06-match");

    // 5. Conversation in real time
    await page.getByTestId("match-send-message").click();
    await page.getByTestId("chat-input").fill("Salut Malo !");
    await page.getByTestId("chat-send").click();
    await page.getByText("Salut Malo !", { exact: true }).and(page.locator(":not(textarea)")).waitFor();

    const conversations = await expectStatus(200, "GET", "/conversations", { token: partner.token });
    const matchId = conversations.conversations[0].matchId;
    const received = await expectStatus(200, "GET", `/conversations/${matchId}/messages`, { token: partner.token });
    assert(received.messages.some((m) => m.body === "Salut Malo !"), "partner should receive the message");

    await expectStatus(201, "POST", `/conversations/${matchId}/messages`, { token: partner.token, body: { body: "Bonjour Zoé, ravi de te lire" } });
    await page.getByText("Bonjour Zoé, ravi de te lire").waitFor({ timeout: 10_000 });
    await shot("07-chat");

    assert(errors.length === 0, `page errors: ${errors.join(" | ")}`);
    console.log(`[e2e-ui] OK (screenshots in ${OUT_DIR})`);
  } catch (error) {
    await shot("failure").catch(() => undefined);
    throw error;
  } finally {
    await browser.close();
    if (partner) {
      await expectStatus(204, "DELETE", "/me", { token: partner.token, body: { password: PASSWORD } }).catch(() => undefined);
    }
    const login = await fetch(`${process.env.E2E_API_URL || "http://localhost:18080"}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email, password: PASSWORD })
    }).then((r) => (r.ok ? r.json() : null));
    if (login) {
      await expectStatus(204, "DELETE", "/me", { token: login.accessToken, body: { password: PASSWORD } }).catch(() => undefined);
    }
  }
}

main().catch((error) => {
  console.error(`[e2e-ui] FAILED: ${error.message}`);
  process.exit(1);
});
