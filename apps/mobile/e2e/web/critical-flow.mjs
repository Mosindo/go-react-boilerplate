// Web E2E for the critical path: register -> onboarding -> discover -> like -> match -> chat (realtime).
// Prerequisites: API running (E2E_API_URL, default http://localhost:18080) and a web export built with the
// same URL: EXPO_PUBLIC_API_URL=http://localhost:18080 npm run export:web
import { createServer } from "node:http";
import { mkdir, readFile, stat } from "node:fs/promises";
import { createRequire } from "node:module";
import { extname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const require = createRequire(import.meta.url);
const { chromium } = require("playwright");
const { makePng } = require("../lib/png.js");

const here = fileURLToPath(new URL(".", import.meta.url));
const DIST = resolve(here, "../../dist");
const API = (process.env.E2E_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PORT = Number(process.env.E2E_WEB_PORT || 4173);
const PASSWORD = "Web-e2e-pass1";
const TIMEOUT = 20_000;
const ARTIFACTS = resolve(here, "../../.e2e");

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".css": "text/css",
  ".json": "application/json",
  ".png": "image/png",
  ".ttf": "font/ttf",
  ".ico": "image/x-icon"
};

function serveDist() {
  const server = createServer(async (req, res) => {
    const urlPath = decodeURIComponent(new URL(req.url, "http://localhost").pathname);
    let filePath = join(DIST, urlPath);
    if (!filePath.startsWith(DIST)) {
      res.writeHead(403).end();
      return;
    }
    try {
      const info = await stat(filePath);
      if (info.isDirectory()) filePath = join(filePath, "index.html");
    } catch {
      filePath = join(DIST, "index.html"); // SPA fallback
    }
    try {
      const body = await readFile(filePath);
      res.writeHead(200, { "Content-Type": MIME[extname(filePath)] || "application/octet-stream" });
      res.end(body);
    } catch {
      res.writeHead(404).end();
    }
  });
  return new Promise((resolveServer) => server.listen(PORT, () => resolveServer(server)));
}

function randomLetters(length) {
  const alphabet = "abcdefghijklmnopqrstuvwxyz";
  return Array.from({ length }, () => alphabet[Math.floor(Math.random() * alphabet.length)]).join("");
}

function log(message) {
  console.log(`[web-e2e] ${message}`);
}

async function onboard(page, { email, firstName, gender, interestedIn, seed }) {
  await page.goto(`http://localhost:${PORT}/`);
  await page.getByTestId("welcome-register").click();
  await page.getByTestId("register-email").fill(email);
  await page.getByTestId("register-password").fill(PASSWORD);
  await page.getByTestId("register-terms").click();
  await page.getByTestId("register-submit").click();

  await page.getByTestId("onboarding-first-name").fill(firstName);
  await page.getByTestId("onboarding-birth-day").fill("14");
  await page.getByTestId("onboarding-birth-month").fill("02");
  await page.getByTestId("onboarding-birth-year").fill(String(new Date().getFullYear() - 30));
  await page.getByTestId(`onboarding-gender-${gender}`).click();
  await page.getByTestId("onboarding-next").click();

  // Server defaults may preselect genders: make the selection exactly [interestedIn].
  for (const gender of ["woman", "man", "nonbinary"]) {
    const chip = page.getByTestId(`onboarding-interested-${gender}`);
    const checked = (await chip.getAttribute("aria-checked")) === "true";
    if (checked !== (gender === interestedIn)) await chip.click();
  }
  await page.getByTestId("onboarding-next").click();

  const chooserPromise = page.waitForEvent("filechooser");
  await page.getByTestId("photo-add").click();
  const chooser = await chooserPromise;
  await chooser.setFiles({ name: "photo.png", mimeType: "image/png", buffer: makePng(400, 500, seed) });
  await page.getByTestId("photo-slot-0").waitFor();
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId("profile-bio").fill(`Bonjour, je suis ${firstName}.`);
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("onboarding-finish").click();
  await page.getByTestId("discover-screen").waitFor();
}

/** Passes on unrelated profiles until the target appears on top, then likes it. */
async function likeInDeck(page, targetName) {
  for (let attempt = 0; attempt < 60; attempt += 1) {
    const card = page.getByTestId("discover-card");
    const empty = page.getByTestId("discover-empty");
    await card.or(empty).first().waitFor();
    if (await empty.isVisible()) {
      throw new Error(`deck exhausted before finding ${targetName}`);
    }
    const label = (await card.getAttribute("aria-label")) || "";
    if (label.startsWith(`${targetName},`)) {
      await page.getByTestId("discover-like").click();
      return;
    }
    await page.getByTestId("discover-pass").click();
    await page.waitForTimeout(350);
  }
  throw new Error(`could not find ${targetName} in the deck`);
}

async function main() {
  const health = await fetch(`${API}/health`).catch(() => null);
  if (!health || !health.ok) throw new Error(`API not reachable at ${API}`);

  const server = await serveDist();
  const browser = await chromium.launch();
  const suffix = randomLetters(6);
  const alice = { email: `alice.${suffix}@e2e.meetsme.test`, firstName: `Alice${suffix}`, gender: "woman", interestedIn: "man", seed: 0 };
  const bruno = { email: `bruno.${suffix}@e2e.meetsme.test`, firstName: `Bruno${suffix}`, gender: "man", interestedIn: "woman", seed: 1 };

  const pages = [];
  try {
    const contextA = await browser.newContext({ viewport: { width: 420, height: 860 } });
    const contextB = await browser.newContext({ viewport: { width: 420, height: 860 } });
    contextA.setDefaultTimeout(TIMEOUT);
    contextB.setDefaultTimeout(TIMEOUT);
    const pageA = await contextA.newPage();
    const pageB = await contextB.newPage();
    pages.push(pageA, pageB);
    for (const page of pages) {
      page.on("pageerror", (error) => console.error(`[browser] ${error.message}`));
      page.on("console", (message) => {
        if (message.type() === "error") console.error(`[browser console] ${message.text()}`);
      });
    }

    await onboard(pageA, alice);
    log(`${alice.firstName} registered and onboarded`);
    await onboard(pageB, bruno);
    log(`${bruno.firstName} registered and onboarded`);

    await pageA.reload();
    await likeInDeck(pageA, bruno.firstName);
    log(`${alice.firstName} liked ${bruno.firstName}`);

    await pageB.reload();
    await likeInDeck(pageB, alice.firstName);
    await pageB.getByTestId("match-modal").waitFor();
    log("match modal shown");

    await pageB.getByTestId("match-send-message").click();
    await pageB.getByTestId("chat-input").fill("Bonjour ! Ravi de ce match.");
    await pageB.getByTestId("chat-send").click();
    await pageB.getByTestId("conversation-screen").getByText("Bonjour ! Ravi de ce match.").waitFor();
    log("message sent");

    const modalA = pageA.getByTestId("match-close");
    if (await modalA.isVisible().catch(() => false)) {
      log("realtime match modal received by the other user");
      await modalA.click();
    }
    await pageA.getByTestId("tab-chats").click();
    await pageA.getByTestId("chats-item-0").click();
    await pageA.getByTestId("conversation-screen").getByText("Bonjour ! Ravi de ce match.").waitFor();
    log("recipient sees the message");

    await pageB.getByTestId("chat-input").fill("Deuxième message en temps réel");
    await pageB.getByTestId("chat-send").click();
    await pageA.getByTestId("conversation-screen").getByText("Deuxième message en temps réel").waitFor();
    log("recipient receives a new message in realtime");

    await pageB.getByTestId("message-read").waitFor();
    log("sender sees the read receipt");

    console.log("\nWeb E2E critical flow passed.");
  } catch (error) {
    await mkdir(ARTIFACTS, { recursive: true });
    await Promise.all(
      pages.map((page, index) => page.screenshot({ path: join(ARTIFACTS, `failure-${index === 0 ? "a" : "b"}.png`) }).catch(() => undefined))
    );
    console.error(`Screenshots saved in ${ARTIFACTS}`);
    throw error;
  } finally {
    await browser.close();
    server.close();
  }
}

main().catch((error) => {
  console.error(`\nWeb E2E failed: ${error.message}`);
  process.exit(1);
});
