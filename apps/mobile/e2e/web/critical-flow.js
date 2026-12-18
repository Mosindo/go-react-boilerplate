// Browser E2E of the critical path on the web build:
// inscription → création du profil (photo comprise) → découverte → like → match
// → conversation (temps réel) → signalement → suppression du compte.
//
//   npm run build:web && npx serve dist -l 8081   (or any static server)
//   E2E_WEB_URL=http://localhost:8081 E2E_API_URL=http://localhost:18080 npm run e2e:web
//
// Requires the `playwright` package and a Chromium build available locally.
const fs = require("fs");
const os = require("os");
const path = require("path");
const { chromium } = require("playwright");
const {
  API_BASE_URL,
  PASSWORD,
  api,
  assert,
  createMember,
  expectStatus,
  makePng,
  uniqueEmail,
  uniqueName
} = require("../helpers");

const WEB_URL = (process.env.E2E_WEB_URL || "http://localhost:8081").replace(/\/+$/, "");
const SHOTS = process.env.E2E_SCREENSHOTS_DIR || "";
const LOCATION = { latitude: -46.41 + Math.random() * 0.01, longitude: 168.35 };

async function shot(page, name) {
  if (!SHOTS) return;
  fs.mkdirSync(SHOTS, { recursive: true });
  await page.screenshot({ path: path.join(SHOTS, `${name}.png`) });
}

async function main() {
  console.log(`[e2e-web] web: ${WEB_URL} — api: ${API_BASE_URL}`);
  const partner = await createMember({ name: uniqueName("Bastien"), gender: "man", interestedIn: ["woman"], ...LOCATION });
  const email = uniqueEmail("ui");
  const firstName = uniqueName("Clara");
  const photoPath = path.join(os.tmpdir(), `lueur-e2e-${Date.now()}.png`);
  fs.writeFileSync(photoPath, makePng(600, 750, 10));

  const browser = await chromium.launch();
  const context = await browser.newContext({
    viewport: { width: 420, height: 860 },
    geolocation: LOCATION,
    permissions: ["geolocation"],
    locale: "fr-FR"
  });
  const page = await context.newPage();
  page.on("dialog", (dialog) => void dialog.accept());
  const byId = (id) => page.getByTestId(id);

  try {
    // 1. Inscription
    await page.goto(WEB_URL);
    await byId("welcome-register").click();
    await byId("register-email").fill(email);
    await byId("register-password").fill(PASSWORD);
    await shot(page, "01-register");
    await byId("register-submit").click();

    // 2. Création du profil
    await byId("onboarding-firstname").waitFor();
    await byId("onboarding-firstname").fill(firstName);
    await byId("birth-day").fill("12");
    await byId("birth-month").fill("04");
    await byId("birth-year").fill("1995");
    await byId("gender-woman").click();
    await byId("interested-man").click();
    await shot(page, "02-onboarding-identity");
    await byId("onboarding-next").click();
    await byId("onboarding-bio").fill("Amatrice de randonnées et de cinéma. Test E2E.");
    await byId("interest-hiking").click();
    await byId("interest-cinema").click();
    await byId("onboarding-save").click();

    const chooser = page.waitForEvent("filechooser");
    await byId("photo-add").click();
    await (await chooser).setFiles(photoPath);
    await byId("photo-slot-0").waitFor({ timeout: 20_000 });
    await shot(page, "03-onboarding-photos");
    await byId("onboarding-photos-next").click();
    await byId("onboarding-locate").click();

    // 3. Découverte : le partenaire a déjà liké, il est classé en tête.
    await byId("discover-screen").waitFor({ timeout: 20_000 });
    const me = await expectStatus(api("/discovery?limit=20", { token: partner.token }), 200, "partner discovery");
    const clara = me.profiles.find((p) => p.firstName === firstName);
    assert(clara, "the partner should discover the new member");
    await expectStatus(
      api("/swipes", { method: "POST", token: partner.token, body: { targetUserId: clara.userId, action: "like" } }),
      201,
      "partner like"
    );
    await byId("swipe-card").waitFor({ timeout: 20_000 });
    let found = false;
    for (let i = 0; i < 40 && !found; i++) {
      const label = await byId("swipe-card").getAttribute("aria-label");
      if (label && label.startsWith(partner.name)) {
        found = true;
        break;
      }
      await byId("discover-pass").click();
      await page.waitForTimeout(400);
    }
    assert(found, `partner ${partner.name} not found in the deck`);
    await shot(page, "04-discover");

    // 4. Like → match
    await byId("discover-like").click();
    await byId("match-modal").waitFor({ timeout: 10_000 });
    await shot(page, "05-match");
    await byId("match-send-message").click();

    // 5. Conversation en temps réel
    await byId("chat-input").fill("Bonjour ! Ravie de ce match 🙂");
    await byId("chat-send").click();
    await page.getByText("Bonjour ! Ravie de ce match 🙂").waitFor();
    await expectStatus(
      api(`/chats/${clara.userId}/messages`, {
        method: "POST",
        token: partner.token,
        body: { content: "Salut Clara, moi aussi !" }
      }),
      201,
      "partner reply"
    );
    await page.getByText("Salut Clara, moi aussi !").waitFor({ timeout: 10_000 });
    await page.getByText("Lu", { exact: true }).waitFor({ timeout: 10_000 });
    await shot(page, "06-chat");

    // 6. Signalement (bloque aussi)
    await byId("chat-menu").click();
    await byId("chat-report").click();
    await byId("report-reason-spam").click();
    await byId("report-submit").click();
    await byId("discover-screen").waitFor({ timeout: 10_000 });
    const chats = await expectStatus(api("/chats", { token: partner.token }), 200, "partner chats");
    assert(chats.chats.length === 0, "reporting must end the match");

    // 7. Suppression du compte
    await byId("tab-me").click();
    await byId("me-account").click();
    await byId("delete-password").fill(PASSWORD);
    await shot(page, "07-account");
    await byId("delete-account").click();
    await byId("welcome-screen").waitFor({ timeout: 10_000 });
    const login = await api("/auth/login", { method: "POST", body: { email, password: PASSWORD } });
    assert(login.status === 401, "deleted account must not log in");
    console.log("[e2e-web] PASS");
  } catch (err) {
    await shot(page, "zz-failure");
    throw err;
  } finally {
    await browser.close();
    await api("/me", { method: "DELETE", token: partner.token, body: { password: PASSWORD } });
    fs.rmSync(photoPath, { force: true });
  }
}

main().catch((err) => {
  console.error(`[e2e-web] FAIL: ${err.stack || err.message}`);
  process.exit(1);
});
