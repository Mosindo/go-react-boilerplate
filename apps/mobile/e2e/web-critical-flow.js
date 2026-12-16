/*
 * Browser end-to-end test of the critical journey on the web build:
 *   sign up -> onboarding (identity, intentions, interests, photo, location)
 *   -> discovery -> like -> match (realtime) -> chat send -> realtime reply.
 *
 * Prerequisites:
 *   - API running with ALLOWED_ORIGINS including the web origin (default http://localhost:8099)
 *   - web build: EXPO_PUBLIC_API_URL=http://localhost:18080 npx expo export --platform web --output-dir dist
 *   - Playwright with Chromium available (`npm i -g playwright && npx playwright install chromium`)
 *
 * Usage: E2E_DIST=dist E2E_API_URL=http://localhost:18080 node e2e/web-critical-flow.js
 */
const fs = require("fs");
const http = require("http");
const os = require("os");
const path = require("path");
const { api, assert, createMember, expectStatus, gradientPng, randomName, uniqueEmail } = require("./helpers");

const DIST = path.resolve(process.env.E2E_DIST || "dist");
const WEB_PORT = Number(process.env.E2E_WEB_PORT || 8099);
const SHOTS = path.resolve(process.env.E2E_SCREENSHOTS || ".e2e/screenshots");

let chromium;
try {
  ({ chromium } = require("playwright"));
} catch {
  console.error("[web-e2e] Playwright is not installed. Run: npm i -g playwright && npx playwright install chromium");
  process.exit(1);
}

const mime = { ".html": "text/html", ".js": "application/javascript", ".json": "application/json", ".ttf": "font/ttf", ".png": "image/png", ".ico": "image/x-icon" };

function serveDist() {
  assert(fs.existsSync(path.join(DIST, "index.html")), `web build not found in ${DIST}`);
  const server = http.createServer((req, res) => {
    const urlPath = decodeURIComponent((req.url || "/").split("?")[0]);
    let file = path.join(DIST, urlPath);
    if (!file.startsWith(DIST) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      file = path.join(DIST, "index.html");
    }
    res.writeHead(200, { "Content-Type": mime[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(WEB_PORT, () => resolve(server)));
}

async function main() {
  fs.mkdirSync(SHOTS, { recursive: true });
  const server = await serveDist();
  const browser = await chromium.launch();
  const context = await browser.newContext({
    viewport: { width: 420, height: 860 },
    geolocation: { latitude: 48.8584, longitude: 2.2945 },
    permissions: ["geolocation"],
    locale: "fr-FR"
  });
  const page = await context.newPage();
  page.on("pageerror", (err) => console.error("[browser error]", err.message));
  const shot = (name) => page.screenshot({ path: path.join(SHOTS, `${name}.png`) });

  // The partner already exists and is looking for men.
  const partner = await createMember({ firstName: randomName(), gender: "woman", interestedIn: ["man"], lat: 48.85, lon: 2.35 });
  const myName = randomName();
  const myEmail = uniqueEmail("web");

  try {
    await page.goto(`http://localhost:${WEB_PORT}/`);
    await page.getByText("Des rencontres sincères").waitFor();
    await shot("01-welcome");

    // Sign up.
    await page.getByTestId("welcome-signup").click();
    await page.getByTestId("signup-email").fill(myEmail);
    await page.getByTestId("signup-password").fill("Password123");
    await page.getByTestId("signup-submit").click();

    // Onboarding: identity.
    await page.getByRole("heading", { name: "Faisons connaissance" }).waitFor();
    await page.getByTestId("onboarding-firstname").fill(myName);
    await page.getByTestId("birth-day").fill("14");
    await page.getByTestId("birth-month").fill("03");
    await page.getByTestId("birth-year").fill("1994");
    await page.getByRole("checkbox", { name: "Homme" }).click();
    await shot("02-onboarding-identity");
    await page.getByTestId("onboarding-next").click();

    // Intentions.
    await page.getByRole("heading", { name: "Vos envies" }).waitFor();
    await page.getByRole("checkbox", { name: "Des femmes" }).click();
    await page.getByRole("checkbox", { name: "Relation sérieuse" }).click();
    await page.getByTestId("onboarding-next").click();

    // About + interests (saves the profile).
    await page.getByRole("heading", { name: "Parlez de vous" }).waitFor();
    await page.getByLabel("Bio").fill("Amateur de randonnées et de cafés en terrasse.");
    await page.getByRole("checkbox", { name: "Randonnée" }).click();
    await page.getByRole("checkbox", { name: "Café" }).click();
    await shot("03-onboarding-about");
    await page.getByTestId("onboarding-next").click();

    // Photos: the web image picker opens a native file chooser.
    await page.getByRole("heading", { name: "Vos photos" }).waitFor();
    const photoFile = path.join(os.tmpdir(), `meetsme-e2e-${Date.now()}.png`);
    fs.writeFileSync(photoFile, gradientPng(480, 600, 3));
    const [chooser] = await Promise.all([page.waitForEvent("filechooser"), page.getByTestId("photo-add-0").click()]);
    await chooser.setFiles(photoFile);
    await page.getByTestId("photo-slot-0").waitFor({ timeout: 20_000 });
    await shot("04-onboarding-photos");
    await page.getByTestId("onboarding-next").click();

    // Location (browser geolocation is granted and mocked).
    await page.getByRole("heading", { name: "Près de chez vous" }).waitFor();
    await page.getByRole("button", { name: "Utiliser ma position" }).click();
    await page.getByText(/^Position enregistrée/).waitFor();
    await page.getByTestId("onboarding-next").click();

    // Discovery shows the partner; like her.
    await page.getByText(partner.firstName, { exact: true }).first().waitFor({ timeout: 15_000 });
    await shot("05-discovery");
    const [likeResponse] = await Promise.all([
      page.waitForResponse((r) => r.url().endsWith("/swipes") && r.request().method() === "POST"),
      page.getByTestId("discovery-like").click()
    ]);
    assert(likeResponse.status() === 201, `like failed with ${likeResponse.status()}`);

    // The partner likes back through the API: the match arrives in real time.
    const partnerFeed = await expectStatus(api("/discovery?limit=20", { token: partner.token }), 200, "partner discovery");
    const me = partnerFeed.profiles.find((p) => p.firstName === myName);
    assert(me, "the new member should appear in the partner's discovery");
    const swipe = await expectStatus(api("/swipes", { method: "POST", token: partner.token, body: { targetUserId: me.userId, action: "like" } }), 201, "partner like");
    assert(swipe.matched, "mutual like should match");
    await page.getByText(`Vous et ${partner.firstName} vous plaisez mutuellement.`).first().waitFor({ timeout: 10_000 });
    await shot("06-match-toast");

    // Open the conversation from the matches tab and send a message.
    await page.getByText("Matchs", { exact: true }).click();
    await page.getByRole("button", { name: `Nouveau match avec ${partner.firstName}` }).click();
    await page.getByTestId("chat-input").fill("Bonjour ! Une randonnée ce week-end ?");
    await page.getByTestId("chat-send").click();
    await page.getByText("Envoyé").waitFor({ timeout: 10_000 });

    const messages = await expectStatus(api(`/matches/${swipe.match.id}/messages`, { token: partner.token }), 200, "partner reads");
    assert(messages.messages[0].body === "Bonjour ! Une randonnée ce week-end ?", "partner should receive the message");

    // Read receipt + realtime reply.
    await expectStatus(api(`/matches/${swipe.match.id}/read`, { method: "POST", token: partner.token }), 200, "partner marks read");
    await page.getByText(/^Vu à/).waitFor({ timeout: 10_000 });
    await expectStatus(api(`/matches/${swipe.match.id}/messages`, { method: "POST", token: partner.token, body: { body: "Avec plaisir 😊" } }), 201, "partner replies");
    await page.getByTestId("chat-bubble").filter({ hasText: "Avec plaisir 😊" }).waitFor({ timeout: 10_000 });
    await shot("07-chat");

    console.log(`[web-e2e] OK — screenshots in ${SHOTS}`);
  } catch (error) {
    await shot("failure").catch(() => undefined);
    throw error;
  } finally {
    await browser.close();
    server.close();
  }
}

main().catch((error) => {
  console.error(`[web-e2e] FAILED: ${error.message}`);
  process.exit(1);
});
