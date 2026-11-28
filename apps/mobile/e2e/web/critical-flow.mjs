// UI end-to-end test of the critical journey, run in Chromium against the
// exported web build (npm run build:web) and a running API:
//
//   register -> onboarding (photo upload, geolocation) -> discovery -> like
//   -> match -> chat (realtime both ways, read receipt) -> block -> delete account
//
// The second member is driven through the API so a single browser suffices.
import { createRequire } from "node:module";
import { mkdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { api, assert, createMember, expectStatus, makePng, PASSWORD, randomArea, uniqueEmail, API_URL } from "../lib.mjs";
import { serve } from "../serve-web.mjs";

const require = createRequire(import.meta.url);
const { chromium } = require("playwright");

const WEB_URL = process.env.E2E_WEB_URL || `http://localhost:${process.env.WEB_PORT || 8081}`;
const SHOTS = process.env.E2E_SCREENSHOTS || "";
const TIMEOUT = 15_000;

function step(label) {
  console.log(`[web-e2e] ${label}`);
}

async function main() {
  step(`web ${WEB_URL} · api ${API_URL}`);
  const server = process.env.E2E_WEB_URL ? null : await serve();
  const area = randomArea();
  const bastien = await createMember({
    name: "Bastien",
    gender: "man",
    interestedIn: ["woman"],
    latitude: area.latitude + 0.02,
    longitude: area.longitude
  });

  const photoPath = join(tmpdir(), `braise-e2e-${Date.now()}.png`);
  writeFileSync(photoPath, makePng(600, 750, 40));
  if (SHOTS) mkdirSync(SHOTS, { recursive: true });

  const browser = await chromium.launch();
  const context = await browser.newContext({
    viewport: { width: 390, height: 844 },
    deviceScaleFactor: 1,
    geolocation: { latitude: area.latitude, longitude: area.longitude },
    permissions: ["geolocation"],
    locale: "fr-FR"
  });
  const page = await context.newPage();
  page.setDefaultTimeout(TIMEOUT);
  const pageErrors = [];
  page.on("pageerror", (err) => pageErrors.push(err.message));
  const shot = async (name) => {
    if (SHOTS) await page.screenshot({ path: join(SHOTS, `${name}.png`) });
  };
  const byTestId = (id) => page.getByTestId(id);

  let chloeEmail = "";
  try {
    // --- Registration ------------------------------------------------------
    await page.goto(WEB_URL);
    await byTestId("welcome-screen").waitFor();
    await shot("01-welcome");
    await byTestId("welcome-register").click();
    chloeEmail = uniqueEmail("chloe");
    await byTestId("register-email").fill(chloeEmail);
    await byTestId("register-password").fill(PASSWORD);
    await byTestId("register-adult").click();
    await byTestId("register-submit").click();
    step("registered");

    // --- Onboarding --------------------------------------------------------
    await byTestId("onboarding-firstname").fill("Chloé");
    await byTestId("onboarding-next").click();
    await byTestId("onboarding-birthdate").fill("12041995");
    await byTestId("onboarding-next").click();
    await byTestId("gender-woman").click();
    await byTestId("onboarding-next").click();
    await byTestId("interested-man").click();
    await byTestId("onboarding-next").click();
    await byTestId("onboarding-step-photos").waitFor();
    const chooser = page.waitForEvent("filechooser");
    await byTestId("photo-add-0").click();
    await (await chooser).setFiles(photoPath);
    await byTestId("photo-slot-0").waitFor();
    await shot("02-onboarding-photos");
    await byTestId("onboarding-next").click();
    await byTestId("onboarding-bio").fill("Amatrice de randonnées et de cafés en terrasse.");
    await byTestId("interest-hiking").click();
    await byTestId("onboarding-next").click();
    await byTestId("onboarding-step-location").waitFor();
    await byTestId("onboarding-next").click();
    await byTestId("discover-screen").waitFor();
    step("onboarding complete");

    // Bastien likes Chloé first (through the API) so Chloé's like matches.
    const chloe = await expectStatus(api("/auth/login", { method: "POST", body: { email: chloeEmail, password: PASSWORD } }), 200, "chloe api login");
    const bastienSees = await expectStatus(api("/discovery", { token: bastien.token }), 200, "bastien discovery");
    assert(
      bastienSees.profiles.some((p) => p.userId === chloe.user.id),
      "Bastien discovers Chloé"
    );
    await expectStatus(
      api("/swipes", { method: "POST", token: bastien.token, body: { targetUserId: chloe.user.id, action: "like" } }),
      201,
      "bastien likes"
    );

    // --- Discovery and match ----------------------------------------------
    await page.getByTestId("swipe-card-name").filter({ hasText: "Bastien" }).waitFor();
    await shot("03-discover");
    await byTestId("action-like").click();
    await byTestId("match-modal").waitFor();
    await shot("04-match");
    step("match celebrated");
    await byTestId("match-message").click();

    // --- Chat (realtime both ways) -----------------------------------------
    await byTestId("chat-screen").waitFor();
    await byTestId("chat-input").fill("Bonjour Bastien ! Une rando ce week-end ?");
    await byTestId("chat-send").click();
    await page.getByTestId("chat-message").filter({ hasText: "Une rando ce week-end" }).waitFor();

    const matches = await expectStatus(api("/matches", { token: bastien.token }), 200, "bastien matches");
    const conversation = matches.matches.find((m) => m.user.id === chloe.user.id);
    assert(conversation && conversation.lastMessage?.body.includes("rando"), "Bastien receives Chloé's message");
    await expectStatus(
      api(`/conversations/${conversation.conversationId}/messages`, { method: "POST", token: bastien.token, body: { body: "Avec plaisir Chloé !" } }),
      201,
      "bastien replies"
    );
    await page.getByTestId("chat-message").filter({ hasText: "Avec plaisir Chloé" }).waitFor();
    step("reply received in realtime");

    await byTestId("chat-input").fill("Super, samedi alors !");
    await byTestId("chat-send").click();
    await page.getByTestId("chat-message").filter({ hasText: "samedi alors" }).waitFor();
    await expectStatus(api(`/conversations/${conversation.conversationId}/read`, { method: "POST", token: bastien.token }), 200, "bastien reads");
    await page.getByTestId("chat-receipt").filter({ hasText: "Lu" }).waitFor();
    await shot("05-chat");
    step("read receipt shown");

    // --- Block from the conversation --------------------------------------
    await byTestId("chat-menu").click();
    await byTestId("chat-block").click();
    await byTestId("confirm-action").click();
    await byTestId("discover-screen").waitFor();
    await byTestId("tab-matches").click();
    await byTestId("matches-screen").waitFor();
    assert((await page.getByTestId("conversation-Bastien").count()) === 0, "blocked conversation disappears");
    await expectStatus(api(`/conversations/${conversation.conversationId}/messages`, { token: bastien.token }), 404, "conversation removed by block");
    step("blocked");

    // --- Account deletion --------------------------------------------------
    await byTestId("tab-me").click();
    await byTestId("me-settings").click();
    await byTestId("settings-delete").click();
    await byTestId("delete-password").fill(PASSWORD);
    await byTestId("delete-submit").click();
    await byTestId("welcome-screen").waitFor();
    await expectStatus(api("/auth/login", { method: "POST", body: { email: chloeEmail, password: PASSWORD } }), 401, "deleted account cannot log in");
    step("account deleted");

    assert(pageErrors.length === 0, `uncaught page errors: ${pageErrors.join(" | ")}`);
    step("PASS");
  } catch (error) {
    await shot("failure").catch(() => undefined);
    throw error;
  } finally {
    await browser.close();
    server?.close();
    await api("/me", { method: "DELETE", token: bastien.token, body: { password: PASSWORD } }).catch(() => undefined);
  }
}

main().catch((error) => {
  console.error(`[web-e2e] FAIL: ${error.message}`);
  process.exit(1);
});
