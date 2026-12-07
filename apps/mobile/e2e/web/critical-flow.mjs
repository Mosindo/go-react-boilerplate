// Browser E2E of the critical journey on the web build, against a real API:
// sign up -> onboarding (profile, preferences, photo, bio, location) -> discover
// -> like -> match -> chat (send + realtime receive) -> activity.
//
// Prerequisites: a running API (E2E_API_URL, default http://localhost:18080)
// whose ALLOWED_ORIGINS contains the web origin, and a web build:
//   EXPO_PUBLIC_API_URL=http://localhost:18080 npm run build:web
//   npm run e2e:web
// Playwright is resolved from the environment (`npm i -g playwright` or npx).
import { createServer } from "node:http";
import { mkdirSync, readFileSync, existsSync, writeFileSync } from "node:fs";
import { createRequire } from "node:module";
import { extname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { PASSWORD, assert, createMember, expectStatus, makePng, request, uniqueEmail } from "../../scripts/lib/e2e-helpers.mjs";

const require = createRequire(import.meta.url);
const { chromium } = require("playwright");

const here = fileURLToPath(new URL(".", import.meta.url));
const dist = resolve(here, "../../dist");
const out = resolve(here, "output");
const PORT = Number(process.env.E2E_WEB_PORT || 8099);
const LAT = 45.75 + Math.random() / 10;
const LON = 4.85 + Math.random() / 10;

const types = {
  ".html": "text/html",
  ".js": "text/javascript",
  ".css": "text/css",
  ".png": "image/png",
  ".ttf": "font/ttf",
  ".json": "application/json"
};

function serve() {
  assert(existsSync(join(dist, "index.html")), "web build missing: run `npm run build:web` first");
  const server = createServer((req, res) => {
    const path = decodeURIComponent((req.url || "/").split("?")[0]);
    let file = join(dist, path);
    if (!file.startsWith(dist) || !existsSync(file) || path === "/") file = join(dist, "index.html");
    res.writeHead(200, { "Content-Type": types[extname(file)] || "application/octet-stream" });
    res.end(readFileSync(file));
  });
  return new Promise((r) => server.listen(PORT, () => r(server)));
}

async function main() {
  mkdirSync(out, { recursive: true });
  const server = await serve();
  const browser = await chromium.launch(process.env.CHROMIUM_PATH ? { executablePath: process.env.CHROMIUM_PATH } : {});
  const context = await browser.newContext({
    viewport: { width: 420, height: 860 },
    geolocation: { latitude: LAT, longitude: LON },
    permissions: ["geolocation"],
    locale: "fr-FR"
  });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const shot = (name) => page.screenshot({ path: join(out, `${name}.png`) });

  try {
    // Partner created through the API, near the test location.
    const ben = await createMember({
      prefix: "ben-web",
      firstName: "Benoît",
      gender: "man",
      interestedIn: ["woman"],
      latitude: LAT,
      longitude: LON
    });
    const email = uniqueEmail("lea-web");

    await page.goto(`http://localhost:${PORT}/`);
    await page.getByTestId("welcome-register").click();
    await page.getByTestId("register-email").fill(email);
    await page.getByTestId("register-password").fill(PASSWORD);
    await page.getByTestId("register-adult").click();
    await shot("01-register");
    await page.getByTestId("register-submit").click();

    // Onboarding: basics
    await page.getByTestId("onboarding-first-name").fill("Léa");
    await page.getByTestId("onboarding-birthdate").fill("14031995");
    await page.getByTestId("gender-woman").click();
    await shot("02-onboarding-basics");
    await page.getByTestId("onboarding-next").click();
    // Preferences
    await page.getByTestId("interested-man").click();
    await page.getByTestId("onboarding-next").click();
    // Photos
    const photoPath = join(out, "lea.png");
    writeFileSync(photoPath, makePng(600, 750, [210, 120, 90]));
    const chooser = page.waitForEvent("filechooser");
    await page.getByTestId("photo-add-0").click();
    await (await chooser).setFiles(photoPath);
    await page.getByTestId("photo-slot-0").waitFor({ timeout: 20_000 });
    await shot("03-onboarding-photo");
    await page.getByTestId("onboarding-next").click();
    // About
    await page.getByTestId("onboarding-bio").fill("Amatrice de randonnées et de cafés en terrasse.");
    await page.getByTestId("interest-hiking").click();
    await page.getByTestId("onboarding-next").click();
    // Location (geolocation granted by the browser context)
    await page.getByTestId("onboarding-location").click();

    await page.getByTestId("discover-screen").waitFor({ timeout: 20_000 });

    // Benoît likes Léa beforehand (API), so Léa's like creates the match.
    const login = await expectStatus(request("/auth/login", { method: "POST", body: { email, password: PASSWORD } }), 200, "login lea");
    await expectStatus(
      request("/swipes", { method: "POST", token: ben.token, body: { targetUserId: login.user.id, action: "like" } }),
      200,
      "ben likes lea"
    );

    await page.getByTestId("swipe-card").waitFor({ timeout: 20_000 });
    assert((await page.getByTestId("swipe-card").getAttribute("aria-label"))?.startsWith("Benoît"), "Benoît is in Léa's deck");
    await shot("04-discover");
    await page.getByTestId("discover-like").click();

    await page.getByTestId("match-screen").waitFor({ timeout: 10_000 });
    await shot("05-match");
    await page.getByTestId("match-send-message").click();

    await page.getByTestId("chat-screen").waitFor();
    await page.getByTestId("chat-input").fill("Bonjour Benoît, ravie de ce match !");
    await page.getByTestId("chat-send").click();
    await page.getByText("Bonjour Benoît, ravie de ce match !").waitFor();

    // Benoît receives it and answers; Léa sees the answer in realtime.
    const convs = await expectStatus(request("/conversations", { token: ben.token }), 200, "ben conversations");
    const conversationId = convs.conversations[0].id;
    const msgs = await expectStatus(request(`/conversations/${conversationId}/messages`, { token: ben.token }), 200, "ben messages");
    assert(
      msgs.messages.some((m) => m.content.includes("ravie de ce match")),
      "Benoît received Léa's message"
    );
    await expectStatus(
      request(`/conversations/${conversationId}/messages`, { method: "POST", token: ben.token, body: { content: "Enchanté Léa !" } }),
      201,
      "ben replies"
    );
    await page.getByText("Enchanté Léa !").waitFor({ timeout: 10_000 });
    await shot("06-chat");

    // Read receipt reached Benoît.
    await page.waitForTimeout(500);
    const after = await expectStatus(request(`/conversations/${conversationId}/messages`, { token: ben.token }), 200, "ben messages after");
    assert(after.peerLastReadAt, "Léa's read receipt is visible to Benoît");

    await page.getByRole("button", { name: "Retour" }).click();
    await page.getByText("Activité").click();
    await page.getByText("Nouveau match").first().waitFor();
    await shot("07-activity");

    assert(errors.length === 0, `no uncaught page errors (${errors.join(" | ")})`);
    console.log("[e2e:web] OK - screenshots in e2e/web/output");
  } catch (err) {
    await shot("failure").catch(() => undefined);
    throw err;
  } finally {
    await browser.close();
    server.close();
  }
}

main().catch((err) => {
  console.error(`[e2e:web] FAILED: ${err.message}`);
  process.exit(1);
});
