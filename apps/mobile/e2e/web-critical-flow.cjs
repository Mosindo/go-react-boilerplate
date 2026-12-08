/*
 * UI end-to-end test of the critical path on the web build:
 * sign up -> onboarding (photo upload, location) -> discovery -> like -> match
 * -> realtime chat -> read receipt -> report -> account deletion.
 *
 * Requires the API (E2E_API_URL) and the exported web app (E2E_WEB_URL, built
 * with `npm run build:web` and served statically). Uses Playwright's Chromium.
 */
const fs = require("fs");
const os = require("os");
const path = require("path");
const { chromium } = require("playwright");
const { api, expectStatus, createCompleteUser, deleteUser, png, uniqueEmail, PASSWORD } = require("./helpers.cjs");

const WEB_URL = process.env.E2E_WEB_URL || "http://localhost:8090";
const OUT = path.join(__dirname, ".output");
const TIMEOUT = 15_000;

function step(name) {
  console.log(`[e2e] ${name}`);
}

async function main() {
  fs.mkdirSync(OUT, { recursive: true });
  const photoPath = path.join(os.tmpdir(), `lueur-e2e-${Date.now()}.png`);
  fs.writeFileSync(photoPath, png(600, 750, [90, 120, 200]));

  const lat = -40 - Math.random() * 5;
  const lng = -120 - Math.random() * 5;
  const email = uniqueEmail("web.lea");
  let bob;
  let leaToken;

  const browser = await chromium.launch();
  const context = await browser.newContext({
    viewport: { width: 420, height: 860 },
    geolocation: { latitude: lat, longitude: lng },
    permissions: ["geolocation"]
  });
  const page = await context.newPage();
  page.setDefaultTimeout(TIMEOUT);
  const consoleErrors = [];
  page.on("pageerror", (err) => consoleErrors.push(err.message));

  try {
    step("sign up");
    await page.goto(WEB_URL);
    await page.getByTestId("welcome-signup").click();
    await page.getByTestId("signup-email").fill(email);
    await page.getByTestId("signup-password").fill(PASSWORD);
    await page.getByTestId("signup-submit").click();

    step("onboarding: basics");
    await page.getByTestId("onboarding-name").fill("Léa");
    await page.getByTestId("birth-day").fill("14");
    await page.getByTestId("birth-month").fill("02");
    await page.getByTestId("birth-year").fill("1994");
    await page.getByTestId("gender-woman").click();
    await page.getByTestId("onboarding-next").click();

    step("onboarding: looking for");
    await page.getByTestId("interested-man").click();
    await page.getByTestId("onboarding-next").click();

    step("onboarding: photo upload");
    const chooser = page.waitForEvent("filechooser");
    await page.getByTestId("photo-add").click();
    await (await chooser).setFiles(photoPath);
    await page.getByText("Main", { exact: true }).waitFor();
    await page.getByTestId("onboarding-next").click();

    step("onboarding: about");
    await page.getByTestId("interest-hiking").click();
    await page.getByTestId("onboarding-next").click();

    step("onboarding: location");
    await page.getByTestId("onboarding-city").fill("Lyon");
    await page.getByText("Use my location").click();
    await page.getByText("Approximate location updated.").waitFor();

    // Léa now exists with a complete profile: create Bob, who already likes her.
    const login = expectStatus(await api("/auth/login", { method: "POST", body: { email, password: PASSWORD } }), 200, "login lea");
    leaToken = login.accessToken;
    bob = await createCompleteUser("web.bob", {
      firstName: "Bob",
      birthdate: "1992-06-01",
      gender: "man",
      interestedIn: ["woman"],
      latitude: lat + 0.03,
      longitude: lng
    });
    expectStatus(
      await api("/discovery/swipes", { method: "POST", token: bob.accessToken, body: { targetUserId: login.user.id, action: "like" } }),
      200,
      "bob likes lea"
    );

    await page.getByTestId("onboarding-finish").click();

    step("discovery: Bob is shown first (he liked Léa)");
    await page
      .getByText(/^Bob, \d+$/)
      .first()
      .waitFor();
    await page.screenshot({ path: path.join(OUT, "01-discover.png") });

    step("like -> match");
    await page.getByTestId("discover-like").click();
    await page.getByTestId("match-modal").waitFor();
    await page.screenshot({ path: path.join(OUT, "02-match.png") });
    await page.getByTestId("match-send-message").click();

    step("chat: send");
    await page.getByTestId("chat-input").fill("Hi Bob! Hiking this weekend?");
    await page.getByTestId("chat-send").click();
    await page.getByText("Hi Bob! Hiking this weekend?").waitFor();
    await page.getByTestId("chat-receipt").getByText("Sent").waitFor();

    step("chat: realtime reply + read receipt");
    const matches = expectStatus(await api("/matches", { token: bob.accessToken }), 200, "bob matches");
    const matchId = matches.matches[0].id;
    expectStatus(await api(`/matches/${matchId}/read`, { method: "POST", token: bob.accessToken }), 200, "bob reads");
    await page.getByTestId("chat-receipt").getByText("Seen").waitFor();
    expectStatus(
      await api(`/matches/${matchId}/messages`, { method: "POST", token: bob.accessToken, body: { body: "Yes! Saturday morning?" } }),
      201,
      "bob replies"
    );
    await page.getByText("Yes! Saturday morning?").waitFor();
    await page.screenshot({ path: path.join(OUT, "03-chat.png") });

    step("report -> conversation closed");
    await page.getByTestId("chat-menu").click();
    await page.getByTestId("safety-report").click();
    await page.getByTestId("reason-spam").click();
    await page.getByTestId("report-submit").click();
    await page.getByText(/has been reported and blocked/).waitFor();
    expectStatus(await api(`/matches/${matchId}/messages`, { token: bob.accessToken }), 404, "conversation closed for bob");
    await page.getByTestId("tab-matches").click();
    await page.getByText("No matches yet").waitFor();

    step("delete account");
    await page.getByTestId("tab-me").click();
    await page.getByTestId("me-account").click();
    await page.getByTestId("delete-password").fill(PASSWORD);
    await page.getByTestId("delete-account").click();
    await page.getByTestId("confirm-delete").click();
    await page.getByText("Your account and all of its data have been deleted.").waitFor();
    expectStatus(await api("/auth/login", { method: "POST", body: { email, password: PASSWORD } }), 401, "deleted account cannot log in");
    leaToken = null;

    if (consoleErrors.length > 0) {
      throw new Error(`uncaught page errors: ${consoleErrors.join(" | ")}`);
    }
    console.log("[e2e] PASS");
  } catch (err) {
    await page.screenshot({ path: path.join(OUT, "failure.png") }).catch(() => undefined);
    throw err;
  } finally {
    await browser.close();
    await deleteUser(bob);
    if (leaToken) {
      await api("/me", { method: "DELETE", token: leaToken, body: { password: PASSWORD } });
    }
    fs.rmSync(photoPath, { force: true });
  }
}

main().catch((err) => {
  console.error(`[e2e] FAIL: ${err.message}`);
  process.exit(1);
});
