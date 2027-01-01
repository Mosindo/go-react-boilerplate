// UI end-to-end test of the critical flow on the web build, with two users
// in two isolated browsers:
//   register -> onboarding (profile, photo, interests, location) -> discover
//   -> like -> mutual like -> match -> realtime chat -> read receipt.
//
// Prerequisites: API running (API_URL, default http://localhost:18080) with
// ALLOWED_ORIGINS including the web origin, and `npm run build:web` done with
// EXPO_PUBLIC_API_URL pointing to the API.
// Usage: npm run e2e:web   (HEADED=1 to watch, SCREENSHOTS=dir to capture)
const http = require("http");
const fs = require("fs");
const path = require("path");
const { chromium } = require("playwright");
const { makePng } = require("../../scripts/testImage");

const API = (process.env.API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PORT = Number(process.env.WEB_PORT || 8081);
const DIST = path.resolve(__dirname, "../../dist");
const SHOTS = process.env.SCREENSHOTS || "";
const PASSWORD = "Password123";

function serveDist() {
  const types = {
    ".html": "text/html",
    ".js": "text/javascript",
    ".css": "text/css",
    ".ttf": "font/ttf",
    ".png": "image/png",
    ".json": "application/json",
    ".ico": "image/x-icon"
  };
  const server = http.createServer((req, res) => {
    const urlPath = decodeURIComponent((req.url || "/").split("?")[0]);
    let file = path.join(DIST, urlPath);
    if (!file.startsWith(DIST) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      file = path.join(DIST, "index.html");
    }
    res.writeHead(200, { "Content-Type": types[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(PORT, () => resolve(server)));
}

async function shot(page, name) {
  if (!SHOTS) return;
  fs.mkdirSync(SHOTS, { recursive: true });
  await page.screenshot({ path: path.join(SHOTS, `${name}.png`) });
}

function step(label) {
  console.log(`  • ${label}`);
}

async function register(page, prefix) {
  const email = `${prefix}_${Date.now()}@web.meetsme.test`;
  await page.goto(`http://localhost:${PORT}/`);
  await page.getByTestId("welcome-register").click();
  await page.getByTestId("register-guidelines").click();
  await page.getByRole("heading", { name: "Règles de bienveillance" }).waitFor();
  await shot(page, `${prefix}-00-guidelines`);
  await page.getByTestId("guidelines-screen").getByTestId("topbar-back").click();
  await page.getByTestId("register-email").fill(email);
  await page.getByTestId("register-password").fill(PASSWORD);
  await page.getByTestId("register-adult").click();
  await page.getByTestId("register-submit").click();
  await page.getByTestId("onboarding-firstname").waitFor();
  return email;
}

async function onboard(page, { name, gender, interestedIn, prefix }) {
  step(`${name}: onboarding`);
  await page.getByTestId("onboarding-firstname").fill(name);
  await page.getByTestId("onboarding-day").fill("14");
  await page.getByTestId("onboarding-month").fill("03");
  await page.getByTestId("onboarding-year").fill("1994");
  await shot(page, `${prefix}-01-identity`);
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId(`gender-${gender}`).click();
  // Choosing a gender pre-fills "interested in"; wait for that render first.
  await page.locator('[data-testid^="interested-"][aria-checked="true"]').first().waitFor();
  for (const g of ["woman", "man", "nonbinary"]) {
    const chip = page.getByTestId(`interested-${g}`);
    const checked = (await chip.getAttribute("aria-checked")) === "true";
    if (checked !== interestedIn.includes(g)) await chip.click();
  }
  await page.getByTestId("goal-serious").click();
  await page.getByTestId("onboarding-next").click();

  step(`${name}: photo upload`);
  await page.getByTestId("photo-add-0").waitFor();
  const chooser = page.waitForEvent("filechooser");
  await page.getByTestId("photo-add-0").click();
  await (await chooser).setFiles({ name: "me.png", mimeType: "image/png", buffer: makePng(480, 600, gender === "woman" ? 200 : 60) });
  await page.getByTestId("photo-slot-0").waitFor({ timeout: 20000 });
  await shot(page, `${prefix}-02-photos`);
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId("interest-travel").click();
  await page.getByTestId("interest-music").click();
  await page.getByTestId("onboarding-bio").fill(`Bonjour, je suis ${name} !`);
  await page.getByTestId("onboarding-next").click();

  step(`${name}: approximate location`);
  await page.getByTestId("onboarding-location").click();
  await page.getByText("Position enregistrée ✓").waitFor();
  await shot(page, `${prefix}-03-location`);
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("discover-screen").waitFor();
}

async function toggleVisibility(page) {
  await page.getByTestId("tab-me").click();
  await page.getByTestId("me-privacy").click();
  const saved = page.waitForResponse((r) => r.url().endsWith("/me/settings") && r.request().method() === "PUT");
  await page.getByRole("switch", { name: "Apparaître dans la découverte" }).click();
  if (!(await saved).ok()) throw new Error("visibility was not saved");
  await page.getByTestId("topbar-back").click();
  await page.getByTestId("tab-discover").click();
}

// Makes a page believe its browser tab is hidden or shown.
async function setTabHidden(page, hidden) {
  await page.evaluate((value) => {
    Object.defineProperty(document, "visibilityState", { configurable: true, get: () => (value ? "hidden" : "visible") });
    Object.defineProperty(document, "hidden", { configurable: true, get: () => value });
    document.dispatchEvent(new Event("visibilitychange"));
  }, hidden);
}

async function call(method, route, token, body) {
  const form = body instanceof FormData;
  const res = await fetch(`${API}${route}`, {
    method,
    headers: { ...(token ? { Authorization: `Bearer ${token}` } : {}), ...(form ? {} : { "Content-Type": "application/json" }) },
    body: form ? body : JSON.stringify(body)
  });
  if (!res.ok) throw new Error(`${method} ${route}: ${res.status} ${await res.text()}`);
  return res.status === 204 ? null : res.json();
}

/** Through the API: Max matches the given user, writes to them, then ends the match. */
async function matchThenLeave(email, geo, emails) {
  const target = await call("POST", "/auth/login", null, { email, password: PASSWORD });
  const maxEmail = `max_${Date.now()}@web.meetsme.test`;
  const max = await call("POST", "/auth/register", null, { email: maxEmail, password: PASSWORD });
  emails.push(maxEmail);
  await call("PUT", "/me/profile", max.accessToken, { firstName: "Max", birthdate: "1994-03-14", gender: "man" });
  await call("PUT", "/me/preferences", max.accessToken, { interestedIn: ["woman"], ageMin: 18, ageMax: 99, maxDistanceKm: 50 });
  await call("PUT", "/me/location", max.accessToken, geo);
  const photo = new FormData();
  photo.append("photo", new Blob([makePng(480, 600, 120)], { type: "image/png" }), "max.png");
  await call("POST", "/me/photos", max.accessToken, photo);
  await call("POST", "/swipes", max.accessToken, { targetUserId: target.user.id, action: "like" });
  const { match } = await call("POST", "/swipes", target.accessToken, { targetUserId: max.user.id, action: "like" });
  await call("POST", `/conversations/${match.conversationId}/messages`, max.accessToken, { body: "Message déplacé" });
  await call("DELETE", `/matches/${match.matchId}`, max.accessToken, {});
}

// Test accounts are always deleted through the public API, even on failure.
async function deleteAccounts(emails) {
  for (const email of emails) {
    try {
      const login = await fetch(`${API}/auth/login`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password: PASSWORD })
      });
      if (!login.ok) continue;
      const { accessToken } = await login.json();
      await fetch(`${API}/me`, {
        method: "DELETE",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${accessToken}` },
        body: JSON.stringify({ password: PASSWORD })
      });
    } catch {
      // best effort
    }
  }
}

async function main() {
  if (!fs.existsSync(path.join(DIST, "index.html"))) {
    throw new Error("dist/ not found: run `EXPO_PUBLIC_API_URL=... npm run build:web` first");
  }
  const health = await fetch(`${API}/health`).catch(() => null);
  if (!health || !health.ok) throw new Error(`API not reachable at ${API}`);

  const server = await serveDist();
  const browser = await chromium.launch({ headless: !process.env.HEADED });
  // Both users share a random isolated spot (Southern Ocean) so that other
  // accounts in the database never interfere with the run.
  const geo = { latitude: -60 - Math.random() * 5, longitude: -100 - Math.random() * 40 };
  const contextOptions = { viewport: { width: 420, height: 860 }, geolocation: geo, permissions: ["geolocation"], locale: "fr-FR" };
  const ctxA = await browser.newContext(contextOptions);
  const ctxB = await browser.newContext(contextOptions);
  const ana = await ctxA.newPage();
  const leo = await ctxB.newPage();
  for (const [p, n] of [
    [ana, "ana"],
    [leo, "leo"]
  ]) {
    p.on("pageerror", (e) => console.error(`[${n} pageerror]`, e.message));
  }

  const emails = [];
  try {
    console.log("[e2e-web] critical flow");
    step("register both users");
    emails.push(await register(ana, "ana"));
    emails.push(await register(leo, "leo"));

    await onboard(ana, { name: "Ana", gender: "woman", interestedIn: ["man"], prefix: "ana" });
    await onboard(leo, { name: "Leo", gender: "man", interestedIn: ["woman"], prefix: "leo" });

    step("Ana pauses her profile, then resumes: her deck is renewed");
    // Ana finished onboarding before Leo existed, so her deck is empty.
    await ana.getByTestId("discover-empty").waitFor();
    await shot(ana, "ana-03b-empty-deck");
    await toggleVisibility(ana);
    await ana.getByTestId("discover-paused").waitFor();
    await shot(ana, "ana-03c-paused");
    await toggleVisibility(ana);

    step("Ana discovers Leo and likes him");
    await ana.getByTestId("discover-card").waitFor();
    await ana.getByLabel(/^Leo, \d+ ans$/).waitFor();
    await shot(ana, "ana-04-discover");

    step("Ana passes by mistake, then likes by mistake: both are undone");
    await ana.getByTestId("discover-pass").click();
    await ana.getByTestId("discover-empty").waitFor();
    await shot(ana, "ana-05-undo");
    await ana.getByTestId("discover-undo").click();
    await ana.getByLabel(/^Leo, \d+ ans$/).waitFor();
    await ana.getByTestId("discover-like").click();
    await leo.getByTestId("tab-likes").click();
    await leo.getByLabel(/^Ana, \d+ ans, vous a liké$/).waitFor();
    await ana.getByTestId("discover-undo").click();
    await ana.getByLabel(/^Leo, \d+ ans$/).waitFor();
    await leo.getByLabel(/^Ana, \d+ ans, vous a liké$/).waitFor({ state: "detached" });
    await ana.getByTestId("discover-like").click();

    step("Leo sees the like in the Likes tab");
    await leo.getByTestId("tab-likes").click();
    await leo.getByLabel(/^Ana, \d+ ans, vous a liké$/).waitFor();
    await shot(leo, "leo-04-likes");

    step("Leo likes back from Ana's profile -> match");
    await leo.getByLabel(/^Ana, \d+ ans, vous a liké$/).click();
    await leo.getByTestId("profile-detail").waitFor();
    await leo.getByTestId("detail-like").click();
    await leo.getByTestId("match-modal").waitFor();
    await shot(leo, "leo-05-match");

    step("Ana receives the match in realtime");
    await ana.getByTestId("match-modal").waitFor({ timeout: 10000 });
    await ana.getByTestId("match-continue").click();

    step("Leo opens the chat and sends a message");
    await leo.getByTestId("match-chat").click();
    await leo.getByTestId("chat-input").fill("Salut Ana, on partage la musique et les voyages !");
    await leo.getByTestId("chat-send").click();
    await leo.getByText("Salut Ana, on partage la musique et les voyages !").waitFor();

    step("Ana gets the message in realtime and answers");
    await ana.getByTestId("tab-messages").click();
    await ana.getByText("Salut Ana, on partage la musique et les voyages !").waitFor({ timeout: 10000 });
    await shot(ana, "ana-06-conversations");
    await ana.getByText("Salut Ana, on partage la musique et les voyages !").click();
    await ana.getByTestId("chat-screen").waitFor();
    await ana.getByTestId("chat-input").fill("Avec plaisir 😊 Tu écoutes quoi en ce moment ?");
    await ana.getByTestId("chat-send").click();

    step("Leo receives the answer and sees the read receipt");
    await leo.getByText("Avec plaisir 😊 Tu écoutes quoi en ce moment ?").waitFor({ timeout: 10000 });
    await ana.getByTestId("message-receipt").filter({ hasText: "Lu" }).waitFor({ timeout: 10000 });
    await shot(leo, "leo-06-chat");
    await shot(ana, "ana-07-chat");

    step("a message received in a hidden tab is only read once the tab is shown");
    await setTabHidden(leo, true);
    await ana.getByTestId("chat-input").fill("Tu es toujours là ?");
    await ana.getByTestId("chat-send").click();
    await leo.getByText("Tu es toujours là ?").waitFor({ timeout: 10000 });
    await ana.getByTestId("message-receipt").filter({ hasText: "Envoyé" }).waitFor();
    await ana.waitForTimeout(500);
    if ((await ana.getByTestId("message-receipt").innerText()) !== "Envoyé") throw new Error("message read in a hidden tab");
    await setTabHidden(leo, false);
    await ana.getByTestId("message-receipt").filter({ hasText: "Lu" }).waitFor({ timeout: 10000 });

    step("a message whose response was lost is not delivered twice");
    const lost = "Réponse perdue en route";
    const sendUrl = (url) => url.pathname.endsWith("/messages");
    await ana.route(sendUrl, async (route) => {
      if (route.request().method() !== "POST") return route.continue();
      await route.fetch();
      return route.abort();
    });
    await ana.getByTestId("chat-input").fill(lost);
    await ana.getByTestId("chat-send").click();
    await leo.getByText(lost).waitFor({ timeout: 10000 });
    for (let i = 0; i < 50 && (await ana.getByTestId("chat-input").inputValue()) !== lost; i++) await ana.waitForTimeout(100);
    await ana.unroute(sendUrl);
    const retried = ana.waitForResponse((r) => r.request().method() === "POST" && sendUrl(new URL(r.url())));
    await ana.getByTestId("chat-send").click();
    if (!(await retried).ok()) throw new Error("the retry was refused");
    await leo.waitForTimeout(500);
    for (const page of [ana, leo]) {
      const copies = await page.getByTestId("chat-screen").getByText(lost, { exact: true }).count();
      if (copies !== 1) throw new Error(`expected the message once, got ${copies}`);
    }

    step("Ana keeps her conversations on screen while the server is failing");
    let failures = 0;
    const listUrl = (url) => url.pathname === "/conversations";
    await ana.route(listUrl, (route) => {
      failures += 1;
      return route.fulfill({ status: 503, headers: { "Access-Control-Allow-Origin": "*" }, json: { error: "down", code: "unavailable" } });
    });
    await ana.getByTestId("chat-input").fill("On en parle ce soir ?");
    await ana.getByTestId("chat-send").click(); // refreshes the list: one try, two retries
    await ana.getByTestId("chat-back").click();
    for (let i = 0; i < 100 && failures < 3; i++) await ana.waitForTimeout(100);
    await ana.waitForTimeout(300);
    if (failures < 3) throw new Error(`expected 3 failed refreshes, got ${failures}`);
    if ((await ana.getByText("Oups").count()) > 0) throw new Error("loaded conversations were replaced by an error");
    await ana.getByText("Vous : On en parle ce soir ?").waitFor();
    await ana.unroute(listUrl);

    step("notifications screen lists the match");
    await ana.getByTestId("tab-discover").click();
    await ana.getByTestId("open-notifications").click();
    await ana.getByText("C'est un match !").first().waitFor();
    await shot(ana, "ana-08-notifications");

    step("Ana, answered from the Likes tab, is gone from Leo's deck");
    await leo.getByTestId("chat-back").click();
    await leo.getByTestId("tab-discover").click();
    await leo.getByTestId("discover-empty").waitFor();

    step("Leo deletes his account from the app");
    await leo.getByTestId("tab-me").click();
    await leo.getByTestId("me-delete").click();
    await leo.getByTestId("delete-password").fill(PASSWORD);
    await leo.getByTestId("delete-confirm").click();
    await leo.getByTestId("dialog-ok").click();
    await leo.getByTestId("welcome-screen").waitFor();

    step("Ana's conversation disappears in realtime");
    await ana.getByTestId("topbar-back").click();
    await ana.getByTestId("tab-messages").click();
    await ana.getByText("Aucun match pour l'instant").waitFor({ timeout: 10000 });

    step("Max matches Ana, writes and unmatches: Ana can still report him");
    await matchThenLeave(emails[0], geo, emails);
    await ana.getByTestId("match-continue").click();
    await ana.getByTestId("tab-me").click();
    await ana.getByTestId("me-ended-matches").click();
    await ana.getByTestId("report-ended-Max").waitFor();
    await shot(ana, "ana-09-ended-matches");
    await ana.getByTestId("report-ended-Max").click();
    await ana.getByTestId("dialog-harassment").click();
    await ana.getByText("Aucun match terminé récemment").waitFor({ timeout: 10000 });
    await ana.getByTestId("ended-matches-screen").getByTestId("topbar-back").click();

    step("Ana changes her password and stays signed in");
    const newPassword = `${PASSWORD}2`;
    await ana.getByTestId("me-password").click();
    await ana.getByTestId("password-current").fill("WrongPassword1");
    await ana.getByTestId("password-new").fill(newPassword);
    await ana.getByTestId("password-submit").click();
    await ana.getByText("Mot de passe incorrect.").waitFor();
    await ana.getByTestId("password-current").fill(PASSWORD);
    await shot(ana, "ana-10-password");
    await ana.getByTestId("password-submit").click();
    await ana.getByTestId("change-password-screen").waitFor({ state: "detached" });
    // Restore the shared password: the final cleanup signs in with it.
    await ana.getByTestId("me-password").click();
    await ana.getByTestId("password-current").fill(newPassword);
    await ana.getByTestId("password-new").fill(PASSWORD);
    await ana.getByTestId("password-submit").click();
    await ana.getByTestId("change-password-screen").waitFor({ state: "detached" });

    step("Ana signs out");
    await ana.getByTestId("me-logout").click();
    await ana.getByTestId("dialog-ok").click();
    await ana.getByTestId("welcome-screen").waitFor();

    console.log("[e2e-web] OK");
  } catch (error) {
    await shot(ana, "failure-ana").catch(() => undefined);
    await shot(leo, "failure-leo").catch(() => undefined);
    throw error;
  } finally {
    await browser.close();
    server.close();
    await deleteAccounts(emails);
  }
}

main().catch((error) => {
  console.error(`[e2e-web] FAILED: ${error.message}`);
  process.exit(1);
});
