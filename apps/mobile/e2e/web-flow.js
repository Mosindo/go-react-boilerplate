/**
 * Browser E2E of the critical journey on the web build, driven by Playwright:
 * sign-up -> onboarding (profile, location, photo upload) -> discovery -> like
 * -> match -> real-time chat with read receipt -> account deletion.
 *
 * A second member is driven through the REST API to like back and reply.
 *
 * Prerequisites: API running (E2E_API_URL, default http://localhost:18080) with
 * ALLOWED_ORIGINS including the web origin, and the web app served
 * (E2E_WEB_URL, default http://localhost:8081) with EXPO_PUBLIC_API_URL set.
 */
const { chromium } = require("playwright");

const API = process.env.E2E_API_URL || "http://localhost:18080";
const WEB = process.env.E2E_WEB_URL || "http://localhost:8081";
const PASSWORD = "Password123";
const SHOTS = process.env.E2E_SCREENSHOTS || "";
let activePage = null;
const stamp = `${Date.now()}${Math.floor(Math.random() * 1000)}`;

function log(step) {
  console.log(`[e2e:web] ${step}`);
}

async function api(path, { method = "GET", token, body, form } = {}) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${path}`, { method, headers, body: form ?? (body ? JSON.stringify(body) : undefined) });
  const text = await res.text();
  const data = text ? JSON.parse(text) : null;
  if (!res.ok) {
    const error = new Error(`${method} ${path} -> ${res.status} ${text}`);
    error.status = res.status;
    throw error;
  }
  return data;
}

async function makePng(page, hue) {
  const dataUrl = await page.evaluate((h) => {
    const c = document.createElement("canvas");
    c.width = 600;
    c.height = 750;
    const g = c.getContext("2d");
    const grad = g.createLinearGradient(0, 0, 0, 750);
    grad.addColorStop(0, `hsl(${h}, 60%, 65%)`);
    grad.addColorStop(1, `hsl(${h + 40}, 50%, 30%)`);
    g.fillStyle = grad;
    g.fillRect(0, 0, 600, 750);
    g.fillStyle = "rgba(255,255,255,0.6)";
    g.beginPath();
    g.arc(300, 320, 150, 0, Math.PI * 2);
    g.fill();
    return c.toDataURL("image/png");
  }, hue);
  return Buffer.from(dataUrl.split(",")[1], "base64");
}

async function shot(page, name) {
  if (SHOTS) await page.screenshot({ path: `${SHOTS}/${name}.png` });
}

async function createPartner(page) {
  const email = `e2e.partner.${stamp}@test.invalid`;
  const session = await api("/auth/register", { method: "POST", body: { email, password: PASSWORD } });
  await api("/profile", {
    method: "PUT",
    token: session.accessToken,
    body: {
      firstName: "Zélie",
      birthDate: "1996-02-11",
      gender: "woman",
      interestedIn: ["man"],
      bio: "Partenaire de test E2E",
      interests: ["hiking", "coffee"],
      maxDistanceKm: 50
    }
  });
  await api("/profile/location", { method: "PUT", token: session.accessToken, body: { latitude: 48.86, longitude: 2.35 } });
  const form = new FormData();
  form.append("file", new Blob([await makePng(page, 330)], { type: "image/png" }), "partner.png");
  await api("/photos", { method: "POST", token: session.accessToken, form });
  return { email, token: session.accessToken, id: session.user.id };
}

async function main() {
  const browser = await chromium.launch();
  const context = await browser.newContext({
    viewport: { width: 420, height: 900 },
    geolocation: { latitude: 48.8566, longitude: 2.3522 },
    permissions: ["geolocation"],
    colorScheme: "dark"
  });
  const page = await context.newPage();
  activePage = page;
  const pageErrors = [];
  page.on("pageerror", (e) => pageErrors.push(e.message));
  page.on("dialog", (dialog) => dialog.accept());

  await page.goto(WEB);
  const partner = await createPartner(page);
  log(`partner ready (${partner.email})`);

  // 1. Sign up.
  const email = `e2e.member.${stamp}@test.invalid`;
  await page.getByTestId("welcome-signup").click();
  await page.getByTestId("signup-email").fill(email);
  await page.getByTestId("signup-password").fill(PASSWORD);
  await page.getByTestId("signup-submit").click();
  log("signed up");

  // 2. Onboarding.
  await page.getByTestId("onboarding-firstname").fill("Hugo");
  await page.getByTestId("birth-day").fill("12");
  await page.getByTestId("birth-month").fill("04");
  await page.getByTestId("birth-year").fill("1995");
  await shot(page, "01-onboarding-identity");
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("gender-man").click();
  await page.getByTestId("interested-woman").click();
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("onboarding-bio").fill("Randonneur du dimanche, amateur de cafés serrés.");
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("interest-hiking").click();
  await page.getByTestId("interest-coffee").click();
  await shot(page, "02-onboarding-interests");
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("onboarding-locate").click();
  log("profile saved, location shared");

  const [chooser] = await Promise.all([page.waitForEvent("filechooser"), page.getByTestId("photo-add").click()]);
  await chooser.setFiles({ name: "me.png", mimeType: "image/png", buffer: await makePng(page, 25) });
  await page.getByLabel("Photo principale, options").waitFor({ timeout: 20000 });
  await shot(page, "03-onboarding-photos");
  await page.getByTestId("onboarding-finish").click();
  log("onboarding complete");

  // 3. Partner likes the new member through the API.
  const me = await api("/auth/login", { method: "POST", body: { email, password: PASSWORD } });
  await api(`/discovery/${me.user.id}/like`, { method: "POST", token: partner.token });

  // 4. Discovery: pass on other profiles until the partner shows up, then like.
  await page.getByTestId("deck-top-card").waitFor({ timeout: 20000 });
  await shot(page, "04-discover");
  for (let i = 0; i < 40; i++) {
    const card = page.getByTestId("deck-top-card");
    if ((await card.getByText(/^Zélie, \d+$/).count()) > 0) break;
    await page.getByTestId("deck-pass").click();
    await page.waitForTimeout(400);
  }
  await page
    .getByTestId("deck-top-card")
    .getByText(/^Zélie, \d+$/)
    .waitFor({ timeout: 10000 });
  await page.getByTestId("deck-like").click();
  await page.getByTestId("match-modal").waitFor({ timeout: 10000 });
  await shot(page, "05-match");
  log("matched");

  // 5. Chat: send, receive in real time, read receipt.
  await page.getByTestId("match-send-message").click();
  await page.getByTestId("chat-input").fill("Salut Zélie ! Tu randonnes où ce week-end ?");
  await page.getByTestId("chat-send").click();
  await page.getByText("Salut Zélie ! Tu randonnes où ce week-end ?").waitFor();

  const conversations = await api("/conversations", { token: partner.token });
  const conversation = conversations.conversations.find((c) => c.profile.firstName === "Hugo");
  if (!conversation || conversation.lastMessage?.body !== "Salut Zélie ! Tu randonnes où ce week-end ?") {
    throw new Error("partner did not receive the message");
  }
  await api(`/conversations/${conversation.id}/read`, { method: "POST", token: partner.token });
  await page.getByTestId("chat-receipt").getByText("Lu").waitFor({ timeout: 10000 });
  await api(`/conversations/${conversation.id}/messages`, {
    method: "POST",
    token: partner.token,
    body: { body: "Dans le Vexin ! Et toi ?" }
  });
  await page.getByText("Dans le Vexin ! Et toi ?").waitFor({ timeout: 10000 });
  await shot(page, "06-chat");
  log("real-time chat and read receipt verified");

  // 6. Conversation list and notifications.
  await page.getByLabel("Retour").first().click();
  await page.getByTestId("tab-matches").click();
  await page.getByTestId("conversation-Zélie").waitFor();
  await shot(page, "07-messages");
  await page.getByTestId("tab-activity").click();
  await page.getByText("Nouveau match !").first().waitFor();
  log("conversation list and notifications verified");

  // 7. Account deletion.
  await page.getByTestId("tab-me").click();
  await shot(page, "08-profile");
  await page.getByTestId("me-settings").click();
  await page.getByTestId("settings-delete").click();
  await page.getByTestId("delete-password").fill(PASSWORD);
  await page.getByTestId("delete-submit").click();
  await page.getByText("Votre compte et toutes vos données ont été supprimés.").waitFor({ timeout: 10000 });
  try {
    await api("/auth/login", { method: "POST", body: { email, password: PASSWORD } });
    throw new Error("deleted account can still log in");
  } catch (e) {
    if (e.status !== 401) throw e;
  }
  const after = await api("/conversations", { token: partner.token });
  if (after.conversations.length !== 0) {
    throw new Error("partner still sees a conversation with the deleted account");
  }
  log("account deletion verified");

  await api("/me", { method: "DELETE", token: partner.token, body: { password: PASSWORD } });
  await browser.close();

  if (pageErrors.length > 0) {
    throw new Error(`uncaught page errors:\n${pageErrors.join("\n")}`);
  }
  log("PASS");
}

main().catch(async (error) => {
  console.error(`[e2e:web] FAIL: ${error.stack || error}`);
  if (SHOTS && activePage) {
    await activePage.screenshot({ path: `${SHOTS}/failure.png` }).catch(() => undefined);
  }
  process.exit(1);
});
