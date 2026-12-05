// Browser E2E of the critical path on the web build:
// register -> onboarding (photo upload) -> discovery -> like -> match -> realtime chat
// -> notifications -> logout/login.
//
// Prerequisites: API running (E2E_API_URL, default http://localhost:18080) with
// ALLOWED_ORIGINS including the web origin, and `npm run build:web` done with
// EXPO_PUBLIC_API_URL pointing to the API. Usage: npm run e2e:web
const fs = require("fs");
const http = require("http");
const path = require("path");
const { chromium } = require("playwright");
const { PASSWORD, assert, expectStatus, register, onboard, request, makePng, uniqueEmail } = require("../support/api");

const DIST = path.resolve(__dirname, "../../dist");
const PORT = Number(process.env.E2E_WEB_PORT || 4173);
const REPORT = path.resolve(__dirname, "report");

function serveDist() {
  const types = {
    ".html": "text/html",
    ".js": "application/javascript",
    ".css": "text/css",
    ".json": "application/json",
    ".ttf": "font/ttf",
    ".png": "image/png"
  };
  const server = http.createServer((req, res) => {
    const clean = decodeURIComponent((req.url || "/").split("?")[0]);
    let file = path.join(DIST, clean);
    if (!file.startsWith(DIST) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      file = path.join(DIST, "index.html");
    }
    res.writeHead(200, { "Content-Type": types[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(PORT, () => resolve(server)));
}

async function main() {
  assert(fs.existsSync(path.join(DIST, "index.html")), "dist/ missing: run npm run build:web first");
  fs.mkdirSync(REPORT, { recursive: true });
  const server = await serveDist();
  const browser = await chromium.launch();
  const spot = { latitude: -40 + Math.random() * 80, longitude: -150 + Math.random() * 300 };
  const context = await browser.newContext({
    viewport: { width: 420, height: 860 },
    geolocation: spot,
    permissions: ["geolocation"],
    locale: "fr-FR"
  });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  const id = (testId) => page.getByTestId(testId);
  const shot = (name) => page.screenshot({ path: path.join(REPORT, `${name}.png`) });
  const email = uniqueEmail("web_zoe");
  let bruno;

  try {
    await page.goto(`http://localhost:${PORT}/`);
    await id("welcome-screen").waitFor();
    await shot("01-welcome");
    await id("welcome-register").click();

    await id("register-email").fill(email);
    await id("register-password").fill(PASSWORD);
    await id("register-adult").click();
    await id("register-submit").click();
    console.log("[web] registered");

    await id("onboarding-basics").waitFor();
    await id("profile-first-name").fill("Zoé");
    await id("birthdate-day").fill("14");
    await id("birthdate-month").fill("02");
    await id("birthdate-year").fill("1995");
    await id("gender-woman").click();
    await shot("02-onboarding-basics");
    await id("onboarding-next").click();

    await id("onboarding-about").waitFor();
    await id("profile-bio").fill("Amatrice de randonnées et de cafés en terrasse.");
    await id("interest-hiking").click();
    await id("interest-coffee").click();
    await id("onboarding-next").click();

    await id("onboarding-preferences").waitFor();
    await id("seeking-man").click();
    await id("distance-10").click();
    await shot("03-onboarding-preferences");
    await id("onboarding-next").click();

    await id("onboarding-location").waitFor();
    await id("location-share").click();
    await page.getByText("Position partagée").waitFor();
    await id("onboarding-next").click();

    await id("onboarding-photos").waitFor();
    const chooser = page.waitForEvent("filechooser");
    await id("photo-add").click();
    await (await chooser).setFiles({ name: "zoe.png", mimeType: "image/png", buffer: makePng(480, 640, 7) });
    await id("photo-slot-0").waitFor({ timeout: 20000 });
    await shot("04-onboarding-photos");
    console.log("[web] onboarding complete");

    // A compatible member nearby who already likes Zoé.
    bruno = await register("web_bruno");
    await onboard(bruno, {
      firstName: "Bruno",
      gender: "man",
      interestedIn: ["woman"],
      age: 32,
      latitude: spot.latitude + 0.01,
      longitude: spot.longitude,
      seed: 3
    });
    const { candidates } = await expectStatus(200, "/discovery/candidates", { token: bruno.token });
    const zoe = candidates.find((c) => c.firstName === "Zoé");
    assert(zoe, "Zoé should be discoverable once onboarded");
    await expectStatus(200, "/swipes", {
      method: "POST",
      token: bruno.token,
      body: { targetUserId: zoe.userId, action: "like" }
    });

    await id("onboarding-next").click();
    await id("discover-screen").waitFor();
    await id(`card-${bruno.id}`).waitFor({ timeout: 15000 });
    await shot("05-discover");

    await id("card-open").first().click();
    await id("profile-detail").waitFor();
    await page.getByText("Profil de test E2E").waitFor();
    await shot("06-profile-detail");
    await id("profile-like").click();
    await id("match-modal").waitFor({ timeout: 10000 });
    await shot("07-match");
    console.log("[web] match");

    await id("match-message").click();
    await id("chat-screen").waitFor();
    await id("chat-title").filter({ hasText: "Bruno" }).waitFor();
    await id("chat-input").fill("Bonjour Bruno !");
    await id("chat-send").click();
    await page.getByText("Bonjour Bruno !").waitFor();

    const conversations = await expectStatus(200, "/conversations", { token: bruno.token });
    const conversationId = conversations.conversations[0].id;
    await expectStatus(201, `/conversations/${conversationId}/messages`, {
      method: "POST",
      token: bruno.token,
      body: { body: "Salut Zoé, ravi du match !" }
    });
    await page.getByText("Salut Zoé, ravi du match !").waitFor({ timeout: 8000 });
    await expectStatus(204, `/conversations/${conversationId}/read`, { method: "POST", token: bruno.token });
    await shot("08-chat");
    console.log("[web] realtime chat ok");

    await id("screen-back").click();
    await id("tab-Matches").click();
    await id(`conversation-${bruno.id}`).waitFor();
    await shot("09-matches");
    await id("tab-Notifications").click();
    await id("notification-match").first().waitFor();
    await shot("10-notifications");
    await id("tab-Me").click();
    await id("me-name").filter({ hasText: "Zoé" }).waitFor();
    await shot("11-me");

    await id("me-settings").click();
    await id("settings-logout").click();
    await id("confirm-accept").click();
    await id("welcome-screen").waitFor();
    await id("welcome-login").click();
    await id("login-email").fill(email);
    await id("login-password").fill(PASSWORD);
    await id("login-submit").click();
    await id("discover-screen").waitFor();
    console.log("[web] logout/login ok");

    assert(errors.length === 0, `page errors: ${errors.join(" | ")}`);
    console.log("[web] PASS");
  } catch (error) {
    await shot("failure").catch(() => undefined);
    throw error;
  } finally {
    const login = await request("/auth/login", { method: "POST", body: { email, password: PASSWORD } });
    if (login.status === 200) {
      await request("/me", { method: "DELETE", token: login.payload.accessToken, body: { password: PASSWORD } });
    }
    if (bruno) {
      await request("/me", { method: "DELETE", token: bruno.token, body: { password: PASSWORD } });
    }
    await browser.close();
    server.close();
  }
}

main().catch((error) => {
  console.error(`[web] FAIL: ${error.message}`);
  process.exit(1);
});
