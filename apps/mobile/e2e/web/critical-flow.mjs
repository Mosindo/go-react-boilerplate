/* eslint-disable no-console */
// Browser end-to-end test of the critical journey on the web build:
// sign up -> onboarding (photo upload, geolocation) -> discover -> like ->
// match -> realtime chat -> read receipt -> report -> account deletion.
//
// Prerequisites: API running (E2E_API_URL, default http://localhost:18080)
// and the web export served (E2E_WEB_URL, default http://localhost:8081).
// Uses the Playwright package available on the machine (`npm i -g playwright`
// or the preinstalled one); no project dependency is added.
import { createRequire } from "node:module";
import { mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { execSync } from "node:child_process";
import { gradientPng, randomLetters } from "../../scripts/lib/fixtures.mjs";

const require = createRequire(import.meta.url);
function loadPlaywright() {
  try {
    return require("playwright");
  } catch {
    const globalRoot = execSync("npm root -g").toString().trim();
    return require(join(globalRoot, "playwright"));
  }
}
const { chromium } = loadPlaywright();

const WEB = process.env.E2E_WEB_URL ?? "http://localhost:8081";
const REPORT_DIR = process.env.E2E_REPORT_DIR ?? join(process.cwd(), "e2e/web/report");
const PASSWORD = "Password123";
mkdirSync(REPORT_DIR, { recursive: true });

function makePng(path, from, to) {
  writeFileSync(path, gradientPng(from, to));
  return path;
}

// --- helpers ----------------------------------------------------------------
let step = 0;
async function shot(page, name) {
  step += 1;
  await page.waitForTimeout(900); // let fades and image transitions settle
  await page.screenshot({ path: join(REPORT_DIR, `${String(step).padStart(2, "0")}-${name}.png`) });
}

function log(msg) {
  console.log(`[e2e-web] ${msg}`);
}

async function signUpAndOnboard(page, { email, firstName, gender, interestedIn, photo, label }) {
  await page.goto(WEB);
  await page.getByTestId("welcome-signup").click();
  await page.getByTestId("signup-email").fill(email);
  await page.getByTestId("signup-password").fill(PASSWORD);
  await page.getByTestId("signup-adult").click();
  await page.getByTestId("signup-terms").click();
  await page.getByTestId("signup-submit").click();

  await page.getByTestId("onboarding-firstname").waitFor();
  await page.getByTestId("onboarding-firstname").fill(firstName);
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId("birthdate-day").fill("14");
  await page.getByTestId("birthdate-month").fill("02");
  await page.getByTestId("birthdate-year").fill("1993");
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId(`gender-${gender}`).click();
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId(`interested-${interestedIn}`).click();
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId("photo-add").waitFor();
  const chooser = page.waitForEvent("filechooser");
  await page.getByTestId("photo-add").click();
  await (await chooser).setFiles(photo);
  await page.getByTestId("photo-slot-0").waitFor({ timeout: 20_000 });
  await shot(page, `${label}-photos`);
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId("onboarding-bio").fill(`Bonjour, je suis ${firstName}. J'aime les longues balades et les bons cafés.`);
  await page.getByTestId("interest-hiking").click();
  await page.getByTestId("interest-coffee").click();
  await page.getByTestId("onboarding-next").click();

  await page.getByTestId("onboarding-location").waitFor();
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("discover-screen").waitFor({ timeout: 20_000 });
  log(`${firstName} onboarded`);
}

// Discovery may contain other profiles (e.g. from previous runs or the demo
// seed): pass them until the expected one is on top, then like it.
async function likeFromDiscover(page, name) {
  for (let i = 0; i < 30; i++) {
    const card = page.getByTestId("discover-card");
    await card.waitFor({ timeout: 15_000 });
    const text = await card.innerText();
    if (text.includes(name)) {
      await shot(page, "alice-discover");
      await page.getByTestId("discover-like").click();
      await page.getByText(new RegExp(`^${name}, \\d+$`)).waitFor({ state: "detached", timeout: 15_000 });
      return;
    }
    await page.getByTestId("discover-pass").click();
    await page.waitForTimeout(400);
  }
  throw new Error(`${name} never showed up in discovery`);
}

async function main() {
  const stamp = Date.now();
  const suffix = randomLetters(5);
  const aliceName = `Alice ${suffix}`;
  const brunoName = `Bruno ${suffix}`;
  const photoA = makePng(join(tmpdir(), `alice-${stamp}.png`), [212, 85, 58], [246, 193, 119]);
  const photoB = makePng(join(tmpdir(), `bruno-${stamp}.png`), [46, 74, 98], [201, 123, 99]);

  const browser = await chromium.launch();
  const ctxOptions = { viewport: { width: 390, height: 844 }, permissions: ["geolocation"], locale: "fr-FR" };
  const bruno = await (await browser.newContext({ ...ctxOptions, geolocation: { latitude: 48.8606, longitude: 2.3376 } })).newPage();
  const alice = await (await browser.newContext({ ...ctxOptions, geolocation: { latitude: 48.8566, longitude: 2.3522 } })).newPage();
  for (const [name, page] of [["bruno", bruno], ["alice", alice]]) {
    page.on("pageerror", (e) => console.error(`[${name}] page error:`, e));
  }

  try {
    await signUpAndOnboard(bruno, { email: `bruno_${stamp}@hearth.test`, firstName: brunoName, gender: "man", interestedIn: "woman", photo: photoB, label: "bruno" });
    await signUpAndOnboard(alice, { email: `alice_${stamp}@hearth.test`, firstName: aliceName, gender: "woman", interestedIn: "man", photo: photoA, label: "alice" });

    // Alice discovers Bruno and likes him.
    await likeFromDiscover(alice, brunoName);
    log("Alice liked Bruno");

    // Bruno sees Alice in "J'aime" (free) and likes back => match.
    await bruno.getByTestId("tab-Likes").click();
    await bruno.reload();
    await bruno.getByTestId("tab-Likes").click();
    await bruno.getByTestId(`like-${aliceName}`).waitFor({ timeout: 15_000 });
    await shot(bruno, "bruno-likes");
    await bruno.getByTestId(`like-${aliceName}`).click();
    await bruno.getByTestId("profile-like").click();
    await bruno.getByTestId("match-celebration").waitFor();
    await shot(bruno, "bruno-match");
    log("Match created");

    // Alice is told in realtime (WebSocket).
    await alice.getByTestId("match-celebration").waitFor({ timeout: 15_000 });
    await shot(alice, "alice-match-realtime");

    // Chat both ways in realtime.
    await bruno.getByTestId("match-send-message").click();
    await bruno.getByTestId("chat-screen").waitFor();
    await bruno.getByTestId("chat-input").fill("Salut Alice ! Ravi de ce match 🙂");
    await bruno.getByTestId("chat-send").click();
    await bruno.getByText("Salut Alice ! Ravi de ce match 🙂").waitFor();

    await alice.getByTestId("match-send-message").click();
    await alice.getByText("Salut Alice ! Ravi de ce match 🙂").waitFor({ timeout: 15_000 });
    await alice.getByTestId("chat-input").fill("Bonjour Bruno ! Un café cette semaine ?");
    await alice.getByTestId("chat-send").click();
    await bruno.getByText("Bonjour Bruno ! Un café cette semaine ?").waitFor({ timeout: 15_000 });
    await alice.getByText("Vu").waitFor({ timeout: 15_000 });
    await shot(alice, "alice-chat");
    await shot(bruno, "bruno-chat");
    log("Realtime chat + read receipt OK");

    // Bruno's conversation list shows the thread.
    await bruno.getByRole("button", { name: "Retour" }).click();
    await bruno.getByTestId("tab-Matches").click();
    await bruno.getByTestId(`conversation-${aliceName}`).waitFor();
    await shot(bruno, "bruno-messages");

    // Alice reports Bruno (auto-block) from the chat menu.
    await alice.getByTestId("chat-menu").click();
    await alice.getByTestId("safety-report").click();
    await alice.getByTestId("report-reason-spam").click();
    await alice.getByTestId("report-submit").click();
    await alice.getByTestId("toast").waitFor();
    await shot(alice, "alice-reported");
    log("Report + block OK");

    // Bruno's thread disappears.
    await bruno.reload();
    await bruno.getByTestId("tab-Matches").click();
    await bruno.getByTestId(`conversation-${aliceName}`).waitFor({ state: "detached", timeout: 15_000 });

    // Bruno deletes his account.
    await bruno.getByTestId("tab-Me").click();
    await bruno.getByTestId("me-settings").click();
    await bruno.getByTestId("settings-delete").click();
    await bruno.getByTestId("delete-password").fill(PASSWORD);
    await bruno.getByTestId("delete-confirm").click();
    await bruno.getByTestId("welcome-screen").waitFor({ timeout: 15_000 });
    await shot(bruno, "bruno-deleted");
    log("Account deletion OK");

    log(`PASS (screenshots in ${REPORT_DIR})`);
  } catch (error) {
    await shot(alice, "failure-alice").catch(() => undefined);
    await shot(bruno, "failure-bruno").catch(() => undefined);
    throw error;
  } finally {
    await browser.close();
  }
}

main().catch((error) => {
  console.error("[e2e-web] FAIL", error);
  process.exit(1);
});
