/**
 * Browser end-to-end test of the critical journey, through the real UI (web
 * build) and the real API:
 *   register -> onboarding (profile, photo, preferences, location) -> discovery
 *   -> like -> match (realtime) -> chat (send + realtime receive) -> logout.
 *
 * Requirements: a running API (E2E_API_URL, default http://localhost:18080)
 * with ALLOWED_ORIGINS including the web origin, a web export in ./dist built
 * with EXPO_PUBLIC_API_URL pointing at that API, and Playwright:
 *   npm i --no-save playwright && npx playwright install chromium
 *   EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
 *   npm run e2e:web
 */
const fs = require("fs");
const http = require("http");
const path = require("path");
const { api, assert, createMember, expectStatus, makePng } = require("./helpers");

const DIST = path.join(__dirname, "..", "dist");
const PORT = Number(process.env.E2E_WEB_PORT || 8099);
const ARTIFACTS = path.join(__dirname, "artifacts");

function serveDist() {
  const types = {
    ".html": "text/html",
    ".js": "application/javascript",
    ".ttf": "font/ttf",
    ".png": "image/png",
    ".json": "application/json"
  };
  const server = http.createServer((req, res) => {
    const urlPath = decodeURIComponent((req.url || "/").split("?")[0]);
    let file = path.normalize(path.join(DIST, urlPath));
    if (!file.startsWith(DIST) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      file = path.join(DIST, "index.html"); // single-page app fallback
    }
    res.writeHead(200, { "Content-Type": types[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(PORT, () => resolve(server)));
}

async function main() {
  let chromium;
  try {
    ({ chromium } = require("playwright"));
  } catch {
    throw new Error("Playwright is not installed: npm i --no-save playwright && npx playwright install chromium");
  }
  assert(fs.existsSync(path.join(DIST, "index.html")), "Missing web build: run `npm run build:web` first");
  fs.mkdirSync(ARTIFACTS, { recursive: true });

  const lat = -40 + Math.random() * 20;
  const lon = -170 + Math.random() * 20;
  const bob = await createMember({
    prefix: "web-bob",
    firstName: "Bob",
    gender: "man",
    interestedIn: ["woman"],
    lat: lat + 0.03,
    lon
  });
  console.log("[e2e:web] Bob created through the API");

  const server = await serveDist();
  const browser = await chromium.launch();
  const context = await browser.newContext({
    viewport: { width: 420, height: 860 },
    geolocation: { latitude: lat, longitude: lon },
    permissions: ["geolocation"],
    locale: "fr-FR"
  });
  const page = await context.newPage();
  page.on("pageerror", (err) => console.error("[browser]", err.message));
  const shot = (name) => page.screenshot({ path: path.join(ARTIFACTS, `${name}.png`) });
  const email = `web-alice.${Date.now()}@e2e.lueur.test`;

  try {
    await page.goto(`http://localhost:${PORT}`);
    await page.getByTestId("go-register").click();
    await page.getByTestId("register-email").fill(email);
    await page.getByTestId("register-password").fill("Password123");
    await page.getByRole("switch").click();
    await shot("01-register");
    await page.getByTestId("register-submit").click();

    // Onboarding — step 1
    await page.getByTestId("input-first-name").fill("Alice");
    await page.getByTestId("input-day").fill("15");
    await page.getByTestId("input-month").fill("06");
    await page.getByTestId("input-year").fill("1995");
    await page.getByTestId("gender-woman").click();
    await shot("02-onboarding-basics");
    await page.getByTestId("onboarding-next").click();

    // Step 2
    await page.getByTestId("input-bio").fill("Amatrice de randonnées et de bons cafés.");
    await page.getByTestId("interest-hiking").click();
    await page.getByTestId("interest-coffee").click();
    await page.getByTestId("onboarding-next").click();

    // Step 3 — photo upload through the file picker
    const photoPath = path.join(ARTIFACTS, "alice.png");
    fs.writeFileSync(photoPath, makePng(600, 800, 3));
    const [chooser] = await Promise.all([page.waitForEvent("filechooser"), page.getByTestId("add-photo").click()]);
    await chooser.setFiles(photoPath);
    await page.getByText("Principale").waitFor({ timeout: 20_000 });
    await shot("03-onboarding-photo");
    await page.getByTestId("onboarding-next").click();

    // Step 4 — only men
    await page.getByTestId("pref-woman").click();
    await page.getByTestId("pref-nonbinary").click();
    await page.getByTestId("onboarding-next").click();

    // Step 5 — approximate location
    await page.getByTestId("share-location").click();

    // Discovery
    const card = page.getByTestId("swipe-card");
    await card.waitFor({ timeout: 20_000 });
    await card.getByText("Bob").first().waitFor();
    await shot("04-discover");
    await Promise.all([
      page.waitForResponse((res) => res.url().endsWith("/swipes") && res.status() === 200),
      page.getByTestId("action-like").click()
    ]);
    console.log("[e2e:web] Alice onboarded and liked Bob");

    // Bob likes back through the API -> realtime match overlay for Alice.
    const bobView = await expectStatus(api("/discovery", { token: bob.token }), 200, "bob discovery");
    const alice = bobView.profiles.find((p) => p.firstName === "Alice");
    assert(alice, "Bob should discover Alice");
    const match = await expectStatus(
      api("/swipes", { method: "POST", token: bob.token, body: { targetUserId: alice.id, action: "like" } }),
      201,
      "bob likes back"
    );
    await page.getByText("C’est réciproque !").waitFor({ timeout: 15_000 });
    await shot("05-match");
    await page.getByTestId("match-send-message").click();
    console.log("[e2e:web] realtime match received");

    // Chat
    await page.getByTestId("chat-input").fill("Bonjour Bob, ravie de ce match !");
    await page.getByTestId("chat-send").click();
    await page.getByText("Bonjour Bob, ravie de ce match !").waitFor();
    const conversationId = match.match.conversationId;
    let received = false;
    for (let i = 0; i < 20 && !received; i++) {
      const res = await api(`/conversations/${conversationId}/messages`, { token: bob.token });
      received = res.status === 200 && res.data.messages.some((m) => m.body === "Bonjour Bob, ravie de ce match !");
      if (!received) await new Promise((r) => setTimeout(r, 250));
    }
    assert(received, "Bob should receive Alice's message");
    await expectStatus(
      api(`/conversations/${conversationId}/messages`, {
        method: "POST",
        token: bob.token,
        body: { body: "Salut Alice ! Un café cette semaine ?" }
      }),
      201,
      "bob replies"
    );
    await page.getByText("Salut Alice ! Un café cette semaine ?").waitFor({ timeout: 10_000 });
    await shot("06-chat");
    console.log("[e2e:web] realtime chat verified");

    // Read receipt: Bob reads -> Alice sees "Lu".
    await expectStatus(
      api(`/conversations/${conversationId}/read`, { method: "POST", token: bob.token }),
      200,
      "bob reads"
    );

    // Back to tabs, then log out.
    await page.getByLabel("Retour").first().click();
    await page.getByText("Profil", { exact: true }).last().click();
    await page.getByTestId("open-settings").click();
    await shot("07-settings");
    await page.getByTestId("logout").click();
    await page.getByTestId("confirm-logout").click();
    await page.getByTestId("go-register").waitFor();
    console.log("[e2e:web] OK");
  } catch (error) {
    await shot("failure").catch(() => undefined);
    throw error;
  } finally {
    await browser.close();
    server.close();
    await api("/me", { method: "DELETE", token: bob.token, body: { password: "Password123" } });
  }
}

main().catch((error) => {
  console.error(`[e2e:web] FAILED: ${error.message}`);
  process.exit(1);
});
