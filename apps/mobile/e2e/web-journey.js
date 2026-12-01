/**
 * End-to-end UI journey on the web build, driven by Playwright against a
 * real API:
 *
 *   sign up → onboarding (profile, photo upload) → discovery → like →
 *   match → chat (send + realtime receive + read receipt) → notifications →
 *   settings → account deletion
 *
 * Prerequisites: API running (MOBILE_E2E_API_URL, default
 * http://localhost:18080) with ALLOWED_ORIGINS including the web origin, and
 * a web build in ./dist (EXPO_PUBLIC_API_URL=<api> npm run build:web).
 *
 *   npm run e2e:web
 */
const http = require("http");
const fs = require("fs");
const path = require("path");
const { makePng, uniqueEmail } = require("./fixtures");

const API = (process.env.MOBILE_E2E_API_URL || "http://localhost:18080").replace(/\/+$/, "");
const PORT = Number(process.env.E2E_WEB_PORT || 8099);
const DIST = path.join(__dirname, "..", "dist");
const OUT = path.join(__dirname, "output");
const PASSWORD = "Password123";

function serveDist() {
  const types = {
    ".html": "text/html",
    ".js": "text/javascript",
    ".json": "application/json",
    ".ttf": "font/ttf",
    ".png": "image/png"
  };
  const server = http.createServer((req, res) => {
    const url = decodeURIComponent((req.url || "/").split("?")[0]);
    let file = path.normalize(path.join(DIST, url));
    if (!file.startsWith(DIST) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
      file = path.join(DIST, "index.html");
    }
    res.writeHead(200, { "Content-Type": types[path.extname(file)] || "application/octet-stream" });
    fs.createReadStream(file).pipe(res);
  });
  return new Promise((resolve) => server.listen(PORT, () => resolve(server)));
}

async function call(method, p, { token, body, form } = {}) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const res = await fetch(`${API}${p}`, {
    method,
    headers,
    body: form ?? (body !== undefined ? JSON.stringify(body) : undefined)
  });
  const text = await res.text();
  if (!res.ok) throw new Error(`${method} ${p} → ${res.status} ${text}`);
  return text ? JSON.parse(text) : null;
}

/** Creates the counterpart member through the API. */
async function createCounterpart() {
  const email = uniqueEmail("e2e_bea");
  const auth = await call("POST", "/auth/register", { body: { email, password: PASSWORD } });
  const token = auth.accessToken;
  await call("PUT", "/me/profile", {
    token,
    body: {
      firstName: "Béa",
      birthdate: "1994-03-08",
      gender: "woman",
      bio: "Randonnée le matin, concerts le soir.",
      relationshipGoal: "long_term",
      city: "Lyon",
      interests: ["hiking", "music", "coffee"]
    }
  });
  await call("PUT", "/me/preferences", {
    token,
    body: { interestedIn: ["man"], minAge: 18, maxAge: 99, maxDistanceKm: 100, discoverable: true, showDistance: true }
  });
  const form = new FormData();
  form.append("photo", new Blob([makePng(480, 640, [232, 140, 110], [90, 40, 70])], { type: "image/png" }), "bea.png");
  await call("POST", "/me/photos", { token, form });
  return { email, token, id: auth.user.id };
}

async function main() {
  if (!fs.existsSync(path.join(DIST, "index.html"))) {
    throw new Error("dist/ not found: run `EXPO_PUBLIC_API_URL=<api> npm run build:web` first");
  }
  fs.mkdirSync(OUT, { recursive: true });
  const server = await serveDist();
  const { chromium } = require("playwright");
  const browser = await chromium.launch();
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, deviceScaleFactor: 1 });
  const page = await context.newPage();
  const consoleErrors = [];
  page.on("pageerror", (err) => consoleErrors.push(String(err)));
  const step = async (name, fn) => {
    process.stdout.write(`  • ${name}… `);
    await fn();
    await page.screenshot({ path: path.join(OUT, `${name.replace(/[^a-z0-9]+/gi, "-").toLowerCase()}.png`) });
    console.log("ok");
  };
  const byId = (id) => page.getByTestId(id);

  const bea = await createCounterpart();
  const email = uniqueEmail("e2e_leo");
  let leoId = "";

  try {
    await page.goto(`http://localhost:${PORT}/`);

    await step("sign up", async () => {
      await byId("signup-email").fill(email);
      await byId("signup-password").fill(PASSWORD);
      await byId("signup-adult").click();
      await byId("signup-submit").click();
      await byId("onboarding-identity").waitFor();
    });

    await step("onboarding identity", async () => {
      await byId("onboarding-next").click();
      await byId("onboarding-error").waitFor();
      await byId("onboarding-firstname").fill("Léo");
      await byId("birth-day").fill("14");
      await byId("birth-month").fill("07");
      await byId("birth-year").fill(String(new Date().getFullYear() - 16));
      await byId("onboarding-next").click();
      await page.getByText("réservé aux personnes majeures").waitFor();
      await byId("birth-year").fill("1992");
      await byId("onboarding-next").click();
      await byId("onboarding-gender").waitFor();
    });

    await step("onboarding gender and preferences", async () => {
      await byId("gender-man").click();
      await byId("onboarding-next").click();
      await byId("interested-woman").click();
      await byId("goal-long_term").click();
      await byId("onboarding-next").click();
      await byId("onboarding-about").waitFor();
    });

    await step("onboarding about", async () => {
      await byId("onboarding-bio").fill("Cuisinier du dimanche, toujours partant pour une rando.");
      await byId("interest-hiking").click();
      await byId("interest-cooking").click();
      await byId("onboarding-next").click();
      await byId("onboarding-photos").waitFor();
    });

    await step("onboarding photo upload", async () => {
      await byId("onboarding-next").click();
      await byId("onboarding-error").waitFor();
      const chooser = page.waitForEvent("filechooser");
      await byId("photo-add").click();
      await (
        await chooser
      ).setFiles({ name: "leo.png", mimeType: "image/png", buffer: makePng(600, 800, [120, 170, 150], [30, 60, 55]) });
      await byId("photo-slot-0").waitFor({ timeout: 20_000 });
      await byId("onboarding-next").click();
      await byId("onboarding-location").waitFor();
    });

    await step("skip location and reach discovery", async () => {
      await byId("onboarding-skip-location").click();
      await byId("discover-screen").waitFor();
      await byId(`card-${bea.id}`).waitFor({ timeout: 15_000 });
      await page.waitForLoadState("networkidle");
    });

    // Béa likes Léo first (through the API), so Léo's like creates a match.
    const login = await call("POST", "/auth/login", { body: { email, password: PASSWORD } });
    leoId = login.user.id;
    await call("POST", "/swipes", { token: bea.token, body: { targetUserId: leoId, action: "like" } });

    await step("view full profile", async () => {
      await byId("card-open").first().click();
      await byId("profile-detail").waitFor();
      await byId("profile-detail").getByText("Randonnée le matin").waitFor();
      await byId("header-back").or(page.getByLabel("Retour").first()).first().click();
      await byId("discover-screen").waitFor();
    });

    await step("like creates a match", async () => {
      // Other members (e.g. seeded demo profiles) may rank first: pass them.
      for (let i = 0; i < 50; i++) {
        const label = await byId("discover-like").getAttribute("aria-label");
        if (label && label.endsWith("Béa")) break;
        await byId("discover-pass").click();
        await page.waitForTimeout(400);
      }
      await byId("discover-like").click();
      await byId("match-modal").waitFor({ timeout: 10_000 });
      await page.getByText("un match").waitFor();
    });

    let conversationId = "";
    await step("chat send", async () => {
      await byId("match-chat").click();
      await byId("chat-screen").waitFor();
      await byId("chat-input").fill("Salut Béa ! Une rando ce week-end ?");
      await byId("chat-send").click();
      await page.getByText("Une rando ce week-end ?").waitFor();
      await byId("message-receipt").waitFor();
      const matches = await call("GET", "/matches", { token: bea.token });
      conversationId = matches.matches.find((m) => m.user.userId === leoId).conversationId;
      const msgs = await call("GET", `/conversations/${conversationId}/messages`, { token: bea.token });
      if (!msgs.messages.some((m) => m.content.includes("Une rando ce week-end")))
        throw new Error("message not persisted");
    });

    await step("chat realtime receive and read receipt", async () => {
      await call("POST", `/conversations/${conversationId}/read`, { token: bea.token });
      await page.getByText("Vu", { exact: true }).waitFor({ timeout: 10_000 });
      await call("POST", `/conversations/${conversationId}/messages`, {
        token: bea.token,
        body: { content: "Avec plaisir, samedi 9h ?" }
      });
      await page.getByText("Avec plaisir, samedi 9h ?").waitFor({ timeout: 10_000 });
    });

    await step("matches list and notifications", async () => {
      await byId("chat-back").click();
      await byId("tab-matches").click();
      await byId(`conversation-${bea.id}`).waitFor();
      await byId("tab-activity").click();
      await byId("notification-match").first().waitFor();
    });

    await step("delete account", async () => {
      await byId("tab-me").click();
      await byId("me-screen").waitFor();
      await byId("open-settings").click();
      await byId("settings-screen").waitFor();
      await byId("delete-account").click();
      await byId("delete-password").fill(PASSWORD);
      await byId("delete-dialog-confirm").click();
      await byId("signup-screen").waitFor({ timeout: 10_000 });
    });

    const remaining = await call("GET", "/matches", { token: bea.token });
    if (remaining.matches.some((m) => m.user.userId === leoId))
      throw new Error("deleted account still visible to its match");
    if (consoleErrors.length > 0) throw new Error(`page errors: ${consoleErrors.join(" | ")}`);
    console.log("[e2e-web] PASS");
  } catch (err) {
    await page.screenshot({ path: path.join(OUT, "failure.png") }).catch(() => undefined);
    throw err;
  } finally {
    await call("DELETE", "/me", { token: bea.token, body: { password: PASSWORD } }).catch(() => undefined);
    await browser.close();
    server.close();
  }
}

main().catch((err) => {
  console.error(`\n[e2e-web] FAIL: ${err.message}`);
  process.exit(1);
});
