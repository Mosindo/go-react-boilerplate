/**
 * Browser end-to-end test of the critical journey, run against the web build of the app:
 *
 *   sign up → onboarding (profile, preferences, interests, photo) → discovery → like →
 *   reciprocal like from "Likes" → match → real-time chat both ways → read receipt →
 *   notifications → profile & preferences edits → report from a profile → block →
 *   unblock → account deletion.
 *
 * Prerequisites: an API reachable at E2E_API_URL backed by an EMPTY database (so the
 * discovery deck is deterministic), and `npm run build:web` built with the same
 * EXPO_PUBLIC_API_URL. Screenshots land in e2e/artifacts/.
 */
const fs = require("node:fs");
const http = require("node:http");
const path = require("node:path");
const zlib = require("node:zlib");
const { chromium } = require("playwright");

const API_URL = process.env.E2E_API_URL || "http://localhost:18080";
const WEB_PORT = Number(process.env.E2E_WEB_PORT || 8081);
const DIST = path.resolve(__dirname, "..", "dist");
const ARTIFACTS = path.resolve(__dirname, "artifacts");
const PASSWORD = "Motdepasse1";
const STEP_TIMEOUT = 15_000;

const MIME = { ".html": "text/html", ".js": "text/javascript", ".json": "application/json", ".ttf": "font/ttf", ".png": "image/png", ".ico": "image/x-icon" };

function serveDist() {
  if (!fs.existsSync(path.join(DIST, "index.html"))) throw new Error("dist/ is missing: run `npm run build:web` first");
  const server = http.createServer((req, res) => {
    const urlPath = decodeURIComponent(new URL(req.url, "http://x").pathname);
    let file = path.join(DIST, urlPath);
    if (!file.startsWith(DIST) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) file = path.join(DIST, "index.html");
    res.writeHead(200, { "Content-Type": MIME[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(WEB_PORT, () => resolve(server)));
}

/** Writes a valid 600x750 PNG (warm gradient) without any image dependency. */
function makePng(file, seed) {
  const w = 600;
  const h = 750;
  const raw = Buffer.alloc((w * 3 + 1) * h);
  for (let y = 0; y < h; y++) {
    raw[y * (w * 3 + 1)] = 0;
    for (let x = 0; x < w; x++) {
      const o = y * (w * 3 + 1) + 1 + x * 3;
      raw[o] = (200 + seed * 20) & 255;
      raw[o + 1] = Math.floor((x / w) * 160) + 40;
      raw[o + 2] = Math.floor((y / h) * 140) + 60;
    }
  }
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (buf) => {
    let c = 0xffffffff;
    for (const b of buf) c = crcTable[(c ^ b) & 255] ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const td = Buffer.concat([Buffer.from(type), data]);
    const c = Buffer.alloc(4);
    c.writeUInt32BE(crc(td));
    return Buffer.concat([len, td, c]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  fs.writeFileSync(
    file,
    Buffer.concat([Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]), chunk("IHDR", ihdr), chunk("IDAT", zlib.deflateSync(raw)), chunk("IEND", Buffer.alloc(0))])
  );
}

const byTestId = (page, id) => page.locator(`[data-testid="${id}"]`).first();
// Stack screens stay mounted underneath, so chat assertions are scoped to the visible thread.
const inChat = (page, text, exact = false) => page.locator('[data-testid="chat-screen"]').last().getByText(text, { exact }).first();

async function shot(page, name) {
  await page.waitForTimeout(400);
  await page.screenshot({ path: path.join(ARTIFACTS, `${name}.png`) });
}

async function signUpAndOnboard(browser, who) {
  const context = await browser.newContext({ viewport: { width: 420, height: 860 }, locale: "fr-FR" });
  const page = await context.newPage();
  page.setDefaultTimeout(STEP_TIMEOUT);
  page.on("pageerror", (err) => console.error(`[${who.name}] page error:`, err.message));
  await page.goto(`http://localhost:${WEB_PORT}/`);

  await byTestId(page, "welcome-signup").click();
  await byTestId(page, "signup-email").fill(who.email);
  await byTestId(page, "signup-password").fill(PASSWORD);
  await byTestId(page, "signup-adult").click();
  if (who.shots) await shot(page, "01-signup");
  await byTestId(page, "signup-submit").click();

  // Step 1: basics
  await byTestId(page, "onboarding-screen").waitFor();
  await byTestId(page, "field-first-name").fill(who.name);
  await byTestId(page, "field-birthdate").fill(who.birthdate);
  await page.getByText(who.gender, { exact: true }).click();
  if (who.shots) await shot(page, "02-onboarding-basics");
  await byTestId(page, "onboarding-next").click();
  // Step 2: preferences
  await page.getByText(who.seeking, { exact: true }).click();
  if (who.shots) await shot(page, "03-onboarding-preferences");
  await byTestId(page, "onboarding-next").click();
  // Step 3: about
  await byTestId(page, "field-bio").fill(who.bio);
  await page.getByText("Randonnée", { exact: true }).click();
  await page.getByText("Cuisine", { exact: true }).click();
  if (who.shots) await shot(page, "04-onboarding-about");
  await byTestId(page, "onboarding-next").click();
  // Step 4: photo upload through the real picker + on-device compression
  const chooser = page.waitForEvent("filechooser");
  await byTestId(page, "photo-add").click();
  await (await chooser).setFiles(who.photo);
  await byTestId(page, "photo-slot-0").waitFor({ timeout: 30_000 });
  if (who.shots) await shot(page, "05-onboarding-photos");
  await byTestId(page, "onboarding-next").click();
  // Step 5: location (skipped: discovery works without it)
  await byTestId(page, "onboarding-skip-location").click();
  await byTestId(page, "discover-screen").waitFor();
  return { context, page };
}

async function main() {
  fs.mkdirSync(ARTIFACTS, { recursive: true });
  const health = await fetch(`${API_URL}/health`).catch(() => null);
  if (!health || !health.ok) throw new Error(`API not reachable at ${API_URL}`);

  const server = await serveDist();
  const browser = await chromium.launch();
  const stamp = Date.now();
  const photoA = path.join(ARTIFACTS, "upload-a.png");
  const photoB = path.join(ARTIFACTS, "upload-b.png");
  makePng(photoA, 1);
  makePng(photoB, 4);

  const alice = {
    name: "Alice",
    email: `alice.${stamp}@e2e.lueur.test`,
    birthdate: "12/04/1994",
    gender: "Femme",
    seeking: "Des hommes",
    bio: "Randonnées et bons petits plats.",
    photo: photoA,
    shots: true
  };
  const chloe = {
    name: "Chloé",
    email: `chloe.${stamp}@e2e.lueur.test`,
    birthdate: "21/01/1996",
    gender: "Femme",
    seeking: "Des hommes",
    bio: "Théâtre et escalade.",
    photo: photoA
  };
  const bruno = {
    name: "Bruno",
    email: `bruno.${stamp}@e2e.lueur.test`,
    birthdate: "03/09/1991",
    gender: "Homme",
    seeking: "Des femmes",
    bio: "Cuisinier du dimanche.",
    photo: photoB
  };

  const pages = [];
  try {
    const a = await signUpAndOnboard(browser, alice);
    pages.push(["alice", a.page]);
    console.log("✓ Alice signed up and completed onboarding");
    const c = await signUpAndOnboard(browser, chloe);
    pages.push(["chloe", c.page]);
    console.log("✓ Chloé signed up and completed onboarding");
    const b = await signUpAndOnboard(browser, bruno);
    pages.push(["bruno", b.page]);
    console.log("✓ Bruno signed up and completed onboarding");

    // Alice discovers Bruno and likes him.
    await byTestId(a.page, "discover-empty-action").click();
    await byTestId(a.page, "deck-top-card").waitFor();
    await a.page.getByText("Bruno, ", { exact: false }).first().waitFor();
    await shot(a.page, "06-discover");
    await byTestId(a.page, "action-like").click();
    await byTestId(a.page, "discover-empty").waitFor();
    console.log("✓ Alice liked Bruno (no match yet)");

    // Bruno sees Alice in Likes and likes back → match.
    await byTestId(b.page, "tab-likes").click();
    await byTestId(b.page, "like-back-Alice").waitFor();
    await shot(b.page, "07-likes");
    await byTestId(b.page, "like-back-Alice").click();
    await byTestId(b.page, "match-screen").waitFor();
    await shot(b.page, "08-match");
    console.log("✓ Reciprocal like created a match");

    // Bruno writes first.
    await byTestId(b.page, "match-message").click();
    await byTestId(b.page, "chat-input").fill("Salut Alice ! Tu randonnes où ?");
    await byTestId(b.page, "chat-send").click();
    await inChat(b.page, "Salut Alice ! Tu randonnes où ?").waitFor();

    // Alice receives it in real time, replies; Bruno receives the reply and the read receipt.
    await byTestId(a.page, "tab-chats").click();
    await byTestId(a.page, "conversation-Bruno").waitFor();
    await shot(a.page, "09-conversations");
    await byTestId(a.page, "conversation-Bruno").click();
    await inChat(a.page, "Salut Alice ! Tu randonnes où ?").waitFor();
    await byTestId(a.page, "chat-input").fill("Dans le Vercors, et toi ?");
    await byTestId(a.page, "chat-send").click();
    await inChat(b.page, "Dans le Vercors, et toi ?").waitFor();
    await inChat(b.page, "Lu", true).waitFor();
    await shot(a.page, "10-chat");
    await shot(b.page, "11-chat-bruno");
    console.log("✓ Real-time chat works both ways, with read receipts");

    // Alice checks her notifications, then edits her bio and her search criteria.
    await byTestId(a.page, "chat-screen").locator('[aria-label="Retour"]').first().click();
    await byTestId(a.page, "tab-discover").click();
    await byTestId(a.page, "open-notifications").click();
    await a.page.getByText("Nouveau match !").first().waitFor();
    await shot(a.page, "12-notifications");
    await byTestId(a.page, "notifications-screen").locator('[aria-label="Retour"]').first().click();
    await byTestId(a.page, "tab-me").click();
    await byTestId(a.page, "open-edit-profile").click();
    await byTestId(a.page, "field-bio").fill("Randonnées, bons petits plats et théâtre.");
    await byTestId(a.page, "edit-profile-save").click();
    await byTestId(a.page, "me-screen").getByText("Randonnées, bons petits plats et théâtre.").waitFor();
    await byTestId(a.page, "me-screen").getByText("Ce que je recherche").click();
    await a.page.getByLabel("Augmenter Âge maximum").click();
    await a.page.getByText("46 ans", { exact: true }).waitFor();
    await a.page.getByText("Enregistrer", { exact: true }).last().click();
    await a.page.getByText("Critères enregistrés.").waitFor();
    await shot(a.page, "13-profile");
    console.log("✓ Notifications, profile edit and preferences edit work");

    // Bruno reports Chloé from her full profile: she leaves his deck.
    await byTestId(b.page, "chat-screen").locator('[aria-label="Retour"]').first().click();
    await byTestId(b.page, "tab-discover").click();
    await byTestId(b.page, "discover-empty-action")
      .click()
      .catch(() => undefined);
    await b.page.getByText("Chloé, ", { exact: false }).first().waitFor();
    await byTestId(b.page, "card-open").click();
    await byTestId(b.page, "detail-report").click();
    await byTestId(b.page, "report-reason-fake_profile").click();
    await shot(b.page, "14-report");
    await byTestId(b.page, "report-submit").click();
    await byTestId(b.page, "discover-empty").waitFor();
    console.log("✓ Reporting from a profile blocks and removes it from discovery");

    await byTestId(b.page, "tab-chats").click();
    await byTestId(b.page, "conversation-Alice").click();
    await inChat(b.page, "Dans le Vercors, et toi ?").waitFor();

    // Alice blocks Bruno: the conversation disappears for both.
    await byTestId(a.page, "tab-chats").click();
    await byTestId(a.page, "conversation-Bruno").click();
    await byTestId(a.page, "chat-menu").click();
    await byTestId(a.page, "chat-block").click();
    await byTestId(a.page, "confirm-accept").click();
    await byTestId(a.page, "conversations-screen").waitFor();
    await a.page.getByText("Aucune conversation").first().waitFor();
    // Bruno is taken out of the closed thread in real time; his inbox is empty too.
    await b.page.locator('[data-testid="chat-screen"]').last().waitFor({ state: "hidden" });
    await byTestId(b.page, "tab-chats").click();
    await b.page.getByText("Aucune conversation").first().waitFor();
    console.log("✓ Blocking closes the conversation on both sides");

    // Alice finds Bruno in her blocked list and unblocks him.
    await byTestId(a.page, "tab-me").click();
    await byTestId(a.page, "open-settings").click();
    await a.page.getByText("Membres bloqués", { exact: true }).click();
    await a.page.getByText("Bruno", { exact: true }).waitFor();
    await a.page.getByText("Débloquer", { exact: true }).click();
    await a.page.getByText("Aucun membre bloqué").waitFor();
    await a.page.locator('[aria-label="Retour"]').last().click();
    console.log("✓ Blocked members can be reviewed and unblocked");

    // Alice deletes her account.
    await byTestId(a.page, "settings-screen").waitFor();
    await shot(a.page, "15-settings");
    await byTestId(a.page, "settings-delete").click();
    await byTestId(a.page, "delete-password").fill(PASSWORD);
    await byTestId(a.page, "delete-confirm").click();
    await byTestId(a.page, "welcome-screen").waitFor();
    const login = await fetch(`${API_URL}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: alice.email, password: PASSWORD })
    });
    if (login.status !== 401) throw new Error(`deleted account can still log in (${login.status})`);
    console.log("✓ Account deletion signs out and erases the account");

    console.log("\nWeb E2E: all critical steps passed.");
  } catch (err) {
    for (const [name, page] of pages) await page.screenshot({ path: path.join(ARTIFACTS, `failure-${name}.png`) }).catch(() => undefined);
    throw err;
  } finally {
    await browser.close();
    server.close();
  }
}

main().catch((err) => {
  console.error("Web E2E failed:", err);
  process.exit(1);
});
