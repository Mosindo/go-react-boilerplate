// UI end-to-end test of the critical journey, run in a real browser against
// the web build of the app and a running API:
//
//   register -> onboarding (profile, photo) -> discover -> like -> match
//   -> realtime conversation in both directions -> notifications
//
// Prerequisites:
//   - API running (default http://localhost:18080) with ALLOWED_ORIGINS
//     containing the web origin (default http://localhost:8081)
//   - web build: EXPO_PUBLIC_API_URL=<api> npm run build:web
//   - Playwright available: npm i --no-save playwright && npx playwright install chromium
//
//   npm run e2e
import { Buffer } from "node:buffer";
import { createServer } from "node:http";
import { readFile, stat } from "node:fs/promises";
import { deflateSync } from "node:zlib";
import { extname, join, normalize } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../dist/", import.meta.url));
const webPort = Number(process.env.E2E_WEB_PORT ?? 8081);
const webUrl = `http://localhost:${webPort}`;
const headless = process.env.E2E_HEADED !== "1";
const run = Date.now().toString(36);
// Unique first names per run so leftovers from a previous run never interfere.
const suffix = Array.from({ length: 3 }, () => String.fromCharCode(97 + Math.floor(Math.random() * 26))).join("");
const A = `Ines${suffix}`;
const B = `Malo${suffix}`;

const types = {
  ".html": "text/html",
  ".js": "text/javascript",
  ".json": "application/json",
  ".ttf": "font/ttf",
  ".png": "image/png",
  ".ico": "image/x-icon"
};

function serveDist() {
  const server = createServer(async (req, res) => {
    const path = normalize(decodeURIComponent((req.url ?? "/").split("?")[0])).replace(/^(\.\.[/\\])+/, "");
    let file = join(root, path);
    try {
      if (!(await stat(file)).isFile()) file = join(root, "index.html");
    } catch {
      file = join(root, "index.html");
    }
    res.setHeader("Content-Type", types[extname(file)] ?? "application/octet-stream");
    res.end(await readFile(file));
  });
  return new Promise((resolve) => server.listen(webPort, () => resolve(server)));
}

// 400x400 gradient PNG used as profile photo.
function png(seed) {
  const size = 400;
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (buf) => {
    let c = 0xffffffff;
    for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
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
  const raw = Buffer.alloc((size * 3 + 1) * size);
  for (let y = 0; y < size; y++) {
    for (let x = 0; x < size; x++) {
      const o = y * (size * 3 + 1) + 1 + x * 3;
      raw[o] = (seed * 70 + x) % 255;
      raw[o + 1] = (y * 255) / size;
      raw[o + 2] = 150;
    }
  }
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(size, 0);
  ihdr.writeUInt32BE(size, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  return Buffer.concat([
    Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

const step = (label) => console.log(`  ▸ ${label}`);

async function onboard(browser, { name, gender, interestedIn, seed }) {
  const context = await browser.newContext({ viewport: { width: 420, height: 860 } });
  const page = await context.newPage();
  page.on("pageerror", (err) => console.error(`[${name}] page error: ${err.message}`));
  const byId = (id) => page.getByTestId(id);

  await page.goto(webUrl);
  await byId("welcome-register").click();
  await byId("register-email").fill(`e2e-${name.toLowerCase()}-${run}@example.com`);
  await byId("register-password").fill("E2ePassword1");
  await byId("register-adult").click();
  await byId("register-submit").click();
  step(`${name}: account created`);

  await byId("onboarding-screen").waitFor();
  await byId("profile-first-name").fill(name);
  await byId("profile-birth-day").fill("14");
  await byId("profile-birth-month").fill("2");
  await byId("profile-birth-year").fill("1993");
  await byId(`profile-gender-${gender}`).click();
  await byId("onboarding-next").click();
  await byId(`pref-interested-${interestedIn}`).click();
  await byId("onboarding-next").click();
  await byId("profile-bio").fill(`Bonjour, je suis ${name} et j'adore les tests automatisés.`);
  await byId("interest-hiking").click();
  await byId("interest-cinema").click();
  await byId("onboarding-next").click();
  step(`${name}: profile saved`);

  const chooser = page.waitForEvent("filechooser");
  await byId("photo-add").click();
  await (await chooser).setFiles({ name: "photo.png", mimeType: "image/png", buffer: png(seed) });
  await byId("photo-slot-0").waitFor({ timeout: 30_000 });
  step(`${name}: photo uploaded`);
  await byId("onboarding-next").click();
  await byId("onboarding-skip-location").click();
  await byId("discover-screen").waitFor();
  step(`${name}: onboarding complete`);
  return { context, page, byId };
}

async function main() {
  let chromium;
  try {
    ({ chromium } = await import("playwright"));
  } catch {
    console.error("Playwright is not installed: npm i --no-save playwright && npx playwright install chromium");
    process.exit(1);
  }
  const server = await serveDist();
  const browser = await chromium.launch({ headless });
  console.log(`[e2e] web ${webUrl}`);
  try {
    const ines = await onboard(browser, { name: A, gender: "woman", interestedIn: "man", seed: 1 });
    const malo = await onboard(browser, { name: B, gender: "man", interestedIn: "woman", seed: 2 });

    // Ines joined first: if her deck is still empty she refreshes it.
    await ines.byId("discover-card").or(ines.byId("discover-empty-action")).first().waitFor();
    if (await ines.byId("discover-empty-action").isVisible()) {
      await ines.byId("discover-empty-action").click();
    }
    await ines.byId("discover-card").waitFor();
    // Pass on any other member (e.g. leftovers on a shared database) until B shows up.
    for (let i = 0; i < 30 && !(await ines.byId("discover-card").getByText(`${B}, `).isVisible()); i++) {
      await ines.byId("discover-pass").click();
      await ines.byId("discover-card").or(ines.byId("discover-empty-action")).first().waitFor();
      if (await ines.byId("discover-empty-action").isVisible()) await ines.byId("discover-empty-action").click();
      await ines.page.waitForTimeout(300);
    }
    await ines.byId("discover-card").getByText(`${B}, `).waitFor();
    await ines.byId("discover-like").click();
    step("Ines liked Malo");

    // Malo sees Ines in his "Likes" tab (free, updated in real time), opens
    // her full profile and likes back: it's a match.
    await malo.byId("tab-likes").click();
    await malo.byId(`like-${A}`).waitFor({ timeout: 15_000 });
    await malo.byId(`like-${A}`).click();
    await malo.byId("public-profile-screen").waitFor();
    await malo.byId("public-profile-screen").getByText(`Bonjour, je suis ${A}`).waitFor();
    await malo.byId("profile-like").click();
    await malo.byId("match-screen").waitFor();
    step("match screen shown");

    await malo.byId("match-send-message").click();
    await malo.byId("chat-input").fill("Salut Ines ! Randonnée ce week-end ?");
    await malo.byId("chat-send").click();
    await malo.byId("chat-screen").getByText("Salut Ines ! Randonnée ce week-end ?").waitFor();
    step("Malo sent a message");

    // Ines receives it in real time in her matches list, opens and replies.
    await ines.byId("tab-matches").click();
    await ines.byId(`conversation-${B}`).waitFor({ timeout: 15_000 });
    await ines.byId(`conversation-${B}`).click();
    await ines.byId("chat-screen").getByText("Salut Ines ! Randonnée ce week-end ?").waitFor();
    await ines.byId("chat-input").fill("Avec plaisir 🙂");
    await ines.byId("chat-send").click();
    step("Ines replied");

    await malo.byId("chat-screen").getByText("Avec plaisir 🙂").waitFor({ timeout: 15_000 });
    await malo.byId("chat-screen").getByText("Lu", { exact: true }).waitFor({ timeout: 15_000 });
    step("Malo received the reply in real time and sees the read receipt");

    // Notifications: Ines got a match notification.
    await ines.byId("chat-back").click();
    await ines.byId("tab-discover").click();
    await ines.byId("open-notifications").click();
    await ines.byId("notifications-screen").getByText(`Nouveau match avec ${B}`).waitFor();
    step("match notification visible");

    // Both members delete their account from the settings (full cleanup).
    await ines.byId("header-back").click();
    await malo.byId("chat-back").click();
    for (const member of [ines, malo]) {
      await member.byId("tab-me").click();
      await member.byId("me-settings").click();
      await member.byId("settings-delete").click();
      await member.byId("delete-password").fill("E2ePassword1");
      await member.byId("delete-submit").click();
      await member.byId("confirm-accept").click();
      await member.byId("welcome-screen").waitFor();
    }
    step("both accounts deleted, back to welcome screen");

    console.log("[e2e] PASS");
  } catch (err) {
    console.error(`[e2e] FAIL: ${err instanceof Error ? err.message : String(err)}`);
    for (const ctx of browser.contexts()) {
      for (const [i, p] of ctx.pages().entries()) {
        await p.screenshot({ path: `e2e-failure-${i}-${Date.now()}.png` }).catch(() => undefined);
      }
    }
    process.exitCode = 1;
  } finally {
    await browser.close();
    server.close();
  }
}

await main();
