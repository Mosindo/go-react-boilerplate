// End-to-end test of the critical journey on the web build of the app:
//   sign up -> onboarding (profile, preferences, location, photo) -> discovery
//   -> like -> mutual match -> real-time chat -> account deletion.
//
// Requirements: the API running with ALLOWED_ORIGINS including the web origin,
// a web export in ./dist (`npm run build:web`) and Playwright with Chromium.
//
//   E2E_API_URL=http://localhost:18080 E2E_WEB_PORT=8081 npm run e2e:web

import { Buffer } from "node:buffer";
import { createServer } from "node:http";
import { readFile, mkdir, writeFile } from "node:fs/promises";
import { createRequire } from "node:module";
import path from "node:path";
import { deflateSync } from "node:zlib";

const require = createRequire(import.meta.url);
const { chromium } = require("playwright");

const API_URL = process.env.E2E_API_URL ?? "http://localhost:18080";
const PORT = Number(process.env.E2E_WEB_PORT ?? 8081);
const DIST = path.resolve(process.env.E2E_WEB_DIST ?? "dist");
const ARTIFACTS = path.resolve("e2e/artifacts");
const PASSWORD = "Password123";
const GEO = { latitude: 45.764, longitude: 4.8357 };

const MIME = {
  ".html": "text/html",
  ".js": "text/javascript",
  ".json": "application/json",
  ".ttf": "font/ttf",
  ".png": "image/png",
  ".ico": "image/x-icon"
};

function serveDist() {
  const server = createServer(async (req, res) => {
    const url = new URL(req.url ?? "/", `http://localhost:${PORT}`);
    let file = path.join(DIST, decodeURIComponent(url.pathname));
    if (!file.startsWith(DIST)) {
      res.writeHead(403).end();
      return;
    }
    try {
      const data = await readFile(file);
      res.writeHead(200, { "Content-Type": MIME[path.extname(file)] ?? "application/octet-stream" }).end(data);
    } catch {
      file = path.join(DIST, "index.html");
      res.writeHead(200, { "Content-Type": "text/html" }).end(await readFile(file));
    }
  });
  return new Promise((resolve) => server.listen(PORT, () => resolve(server)));
}

// Minimal valid PNG (solid colour) generated without dependencies.
function png(width, height, [r, g, b]) {
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (buf) => {
    let c = 0xffffffff;
    for (const byte of buf) c = crcTable[(c ^ byte) & 0xff] ^ (c >>> 8);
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
  ihdr.writeUInt32BE(width, 0);
  ihdr.writeUInt32BE(height, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < width; x++) {
      const i = y * (width * 3 + 1) + 1 + x * 3;
      raw[i] = r;
      raw[i + 1] = (g + y) % 256;
      raw[i + 2] = b;
    }
  }
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

function assert(condition, message) {
  if (!condition) throw new Error(`Assertion failed: ${message}`);
}

async function newMember(browser, label) {
  const context = await browser.newContext({
    viewport: { width: 420, height: 860 },
    geolocation: GEO,
    permissions: ["geolocation"],
    locale: "fr-FR"
  });
  const page = await context.newPage();
  page.on("pageerror", (err) => console.error(`[${label}] page error:`, err.message));
  page.on("dialog", (dialog) => dialog.accept());
  await page.goto(`http://localhost:${PORT}/`);
  return { context, page, label };
}

async function shot(page, name) {
  await page.screenshot({ path: path.join(ARTIFACTS, `${name}.png`) });
}

async function signUpAndOnboard({ page, label }, { name, gender, interestedIn, interest, photoFile }) {
  const email = `e2e.${label}.${Date.now()}@test.lueur.invalid`;
  await page.getByTestId("go-register").click();
  await page.getByTestId("register-email").fill(email);
  await page.getByTestId("register-password").fill(PASSWORD);
  await page.getByTestId("register-submit").click();

  // Step 1: basics. Underage first, to check the 18+ rule client-side.
  await page.getByTestId("onboarding-screen").waitFor();
  await page.getByTestId("profile-first-name").fill(name);
  await page.getByTestId("profile-birth-day").fill("12");
  await page.getByTestId("profile-birth-month").fill("04");
  await page.getByTestId("profile-birth-year").fill(String(new Date().getFullYear() - 16));
  await page.getByTestId(`gender-${gender}`).click();
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("birthdate-error").waitFor();
  await page.getByTestId("profile-birth-year").fill("1994");
  await page.getByTestId("onboarding-next").click();

  // Step 2: bio and interests (saves the profile).
  await page.getByTestId("profile-bio").fill(`Bonjour, je suis ${name}.`);
  await page.getByTestId(`interest-${interest}`).click();
  await page.getByTestId("onboarding-next").click();

  // Step 3: preferences.
  await page.getByTestId(`interested-${interestedIn}`).click();
  await page.getByTestId("onboarding-next").click();

  // Step 4: location (granted geolocation in the browser context).
  await page.getByTestId("location-allow").click();

  // Step 5: photos.
  await page.getByTestId("photo-add").waitFor();
  const chooser = page.waitForEvent("filechooser");
  await page.getByTestId("photo-add").click();
  await (await chooser).setFiles(photoFile);
  await page.getByTestId("photo-0").waitFor({ timeout: 20_000 });
  await shot(page, `${label}-onboarding-photos`);
  await page.getByTestId("onboarding-finish").click();
  await page.getByTestId("discover-screen").waitFor();
  return email;
}

async function main() {
  await mkdir(ARTIFACTS, { recursive: true });
  const photoA = path.join(ARTIFACTS, "photo-a.png");
  const photoB = path.join(ARTIFACTS, "photo-b.png");
  await writeFile(photoA, png(480, 600, [220, 120, 90]));
  await writeFile(photoB, png(480, 600, [90, 120, 200]));

  const health = await fetch(`${API_URL}/health`).catch(() => null);
  assert(health?.ok, `API not reachable at ${API_URL}`);

  const server = await serveDist();
  const browser = await chromium.launch();
  try {
    const bob = await newMember(browser, "bob");
    const alice = await newMember(browser, "alice");

    console.log("1. Bob signs up and completes onboarding");
    await signUpAndOnboard(bob, {
      name: "Bob",
      gender: "man",
      interestedIn: "woman",
      interest: "music",
      photoFile: photoB
    });

    console.log("2. Alice signs up, completes onboarding and discovers Bob");
    await signUpAndOnboard(alice, {
      name: "Alice",
      gender: "woman",
      interestedIn: "man",
      interest: "music",
      photoFile: photoA
    });
    // Other members of the same database may be ranked first: pass until Bob shows up.
    for (let i = 0; i < 30; i++) {
      await alice.page.getByTestId("swipe-card").waitFor({ timeout: 15_000 });
      const name = await alice.page.getByTestId("card-name").first().innerText();
      if (name.startsWith("Bob")) break;
      await alice.page.getByTestId("swipe-pass").click();
      await alice.page.waitForTimeout(400);
    }
    const shown = await alice.page.getByTestId("card-name").first().innerText();
    assert(shown.startsWith("Bob, 3"), `Alice should see Bob with his age, got "${shown}"`);
    await shot(alice.page, "alice-discover");

    console.log("3. Alice opens Bob's full profile and likes him");
    await alice.page.getByTestId("swipe-info").click();
    await alice.page.getByTestId("profile-view").waitFor();
    await alice.page.getByTestId("sheet-like").click();
    await alice.page.waitForTimeout(800);

    console.log("4. Bob sees Alice in Likes and likes back -> match");
    await bob.page.getByTestId("tab-likes").click();
    await bob.page.locator('[data-testid^="like-"]').first().waitFor({ timeout: 15_000 });
    await shot(bob.page, "bob-likes");
    await bob.page.locator('[data-testid^="like-"]').first().click();
    await bob.page.getByTestId("like-back").click();
    await bob.page.getByTestId("match-modal").waitFor();
    await shot(bob.page, "bob-match");
    await bob.page.getByTestId("match-write").click();

    console.log("5. Bob writes to Alice");
    await bob.page.getByTestId("chat-screen").waitFor();
    await bob.page.getByTestId("chat-input").fill("Salut Alice ! Ravi de ce match.");
    await bob.page.getByTestId("chat-send").click();
    await bob.page.getByTestId("chat-message").getByText("Salut Alice ! Ravi de ce match.").waitFor();

    console.log("6. Alice receives the match and the message");
    await alice.page.getByTestId("tab-matches").click();
    await alice.page.locator('[data-testid^="match-"]').first().waitFor({ timeout: 15_000 });
    await alice.page.locator('[data-testid^="match-"]').first().click();
    await alice.page.getByTestId("chat-message").getByText("Salut Alice ! Ravi de ce match.").waitFor({ timeout: 15_000 });

    console.log("7. Alice replies; Bob receives it in real time and sees the read receipt");
    await alice.page.getByTestId("chat-input").fill("Coucou Bob 🙂");
    await alice.page.getByTestId("chat-send").click();
    await bob.page.getByTestId("chat-message").getByText("Coucou Bob 🙂").waitFor({ timeout: 10_000 });
    await alice.page.getByText(/· (Envoyé|Lu)/).waitFor();
    await shot(bob.page, "bob-chat");
    await shot(alice.page, "alice-chat");

    console.log("8. Bob deletes his account");
    await bob.page.getByTestId("back-button").click();
    await bob.page.getByTestId("tab-me").click();
    await bob.page.getByTestId("link-delete-account").click();
    await bob.page.getByTestId("delete-password").fill(PASSWORD);
    await bob.page.getByTestId("delete-confirm").click();
    await bob.page.getByTestId("welcome-screen").waitFor({ timeout: 15_000 });

    console.log("9. Alice's open conversation closes in real time and disappears from her list");
    await alice.page.getByTestId("chat-gone").waitFor({ timeout: 15_000 });
    await shot(alice.page, "alice-chat-gone");
    await alice.page.getByRole("button", { name: "Retour" }).click();
    await alice.page.getByTestId("matches-empty").waitFor({ timeout: 15_000 });

    console.log("E2E critical flow: OK");
  } catch (error) {
    for (const ctx of browser.contexts()) {
      for (const [i, p] of ctx.pages().entries()) {
        await p
          .screenshot({ path: path.join(ARTIFACTS, `failure-${browser.contexts().indexOf(ctx)}-${i}.png`) })
          .catch(() => undefined);
      }
    }
    throw error;
  } finally {
    await browser.close();
    server.close();
  }
}

main().catch((error) => {
  console.error(error);
  process.exit(1);
});
