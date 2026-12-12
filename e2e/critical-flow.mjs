// End-to-end test of Lueur's critical flow, driven through the real web build
// of the Expo app against a running API:
//   register → onboarding (profile, preferences, interests, photo) → discovery
//   → like → mutual like → match → realtime chat → read → notifications
//   → account deletion.
//
// Usage (see e2e/README.md):
//   E2E_API_URL=http://localhost:18080 node critical-flow.mjs
//
// The web bundle must be built with EXPO_PUBLIC_E2E=1 and EXPO_PUBLIC_API_URL
// pointing at the same API (the script builds it unless E2E_SKIP_BUILD=1).
import { execFileSync } from "node:child_process";
import { createReadStream, existsSync, statSync } from "node:fs";
import { createServer } from "node:http";
import { extname, join, normalize, resolve } from "node:path";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";

// require() also honours NODE_PATH, so a globally provisioned Playwright works too.
const { chromium } = createRequire(import.meta.url)("playwright");

const here = fileURLToPath(new URL(".", import.meta.url));
const mobileDir = resolve(here, "../apps/mobile");
const distDir = join(mobileDir, "dist-web");
const API_URL = process.env.E2E_API_URL ?? "http://localhost:18080";
const PORT = Number(process.env.E2E_WEB_PORT ?? 4173);
const PASSWORD = "Ui-test-password-1";
const RUN = Math.random().toString(36).replace(/[^a-z]/g, "").slice(0, 5);
const sel = (id) => `[data-testid="${id}"]`;

function build() {
  if (process.env.E2E_SKIP_BUILD === "1") return;
  console.log("• building web bundle…");
  execFileSync("npx", ["expo", "export", "--platform", "web", "--output-dir", "dist-web", "--clear"], {
    cwd: mobileDir,
    stdio: "inherit",
    env: { ...process.env, EXPO_PUBLIC_API_URL: API_URL, EXPO_PUBLIC_E2E: "1" }
  });
}

const types = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css", ".json": "application/json", ".png": "image/png", ".ttf": "font/ttf", ".ico": "image/x-icon" };

function serve() {
  const server = createServer((req, res) => {
    const path = normalize(decodeURIComponent((req.url ?? "/").split("?")[0])).replace(/^(\.\.[/\\])+/, "");
    let file = join(distDir, path);
    if (!file.startsWith(distDir) || !existsSync(file) || statSync(file).isDirectory()) {
      file = join(distDir, "index.html"); // SPA fallback
    }
    res.writeHead(200, { "Content-Type": types[extname(file)] ?? "application/octet-stream" });
    createReadStream(file).pipe(res);
  });
  return new Promise((ok) => server.listen(PORT, () => ok(server)));
}

async function newUser(browser, name) {
  const context = await browser.newContext({ viewport: { width: 420, height: 860 } });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", (e) => errors.push(String(e)));
  page.on("console", (m) => {
    // A 404 on /me/profile before onboarding is expected.
    if (m.type() === "error" && !m.text().includes("404")) errors.push(m.text());
  });
  return { page, errors, name, email: `${name.toLowerCase()}.${Date.now()}@e2e.lueur.invalid` };
}

async function onboard(user, gender, interestedIn) {
  const p = user.page;
  await p.goto(`http://localhost:${PORT}`);
  await p.click(sel("welcome-register-button"));
  await p.fill(sel("auth-email-input"), user.email);
  await p.fill(sel("auth-password-input"), PASSWORD);
  await p.click(sel("auth-submit-button"));

  await p.waitForSelector(sel("onboarding-first-name-input"));
  await p.fill(sel("onboarding-first-name-input"), user.name);
  await p.fill(sel("onboarding-birthdate-input"), "1993-04-02");
  await p.click(sel(`onboarding-gender-${gender}`));
  await p.click(sel("onboarding-next-button"));

  await p.click(sel(`onboarding-interested-${interestedIn}`));
  await p.click(sel("onboarding-next-button"));

  await p.fill(sel("onboarding-bio-input"), `Hi, I'm ${user.name}.`);
  await p.fill(sel("onboarding-city-input"), "Lyon");
  await p.click(sel("interest-chip-hiking"));
  await p.click(sel("onboarding-next-button"));

  await p.click(sel("onboarding-e2e-photo-button"));
  await p.waitForSelector(sel("photo-slot-0"), { timeout: 15_000 });
  await p.click(sel("onboarding-next-button"));
  await p.click(sel("onboarding-skip-location-button"));
  await p.waitForSelector(sel("tab-discover"), { timeout: 15_000 });
  console.log(`✓ ${user.name} registered and onboarded`);
}

/** Passes other profiles until `targetName` shows up, then likes it. */
async function findAndLike(user, targetName) {
  const p = user.page;
  for (let i = 0; i < 60; i++) {
    const card = await p.waitForSelector(`${sel("discover-card")}, ${sel("discover-empty")}`, { timeout: 15_000 });
    if ((await card.getAttribute("data-testid")) === "discover-empty") {
      // The deck may refill on its own (focus/auto refetch) before we click.
      await p.getByText("Check again").click({ timeout: 2_000 }).catch(() => undefined);
      await p.waitForTimeout(500);
      continue;
    }
    if ((await card.textContent()).includes(targetName)) {
      await p.click(sel("discover-like-button"));
      console.log(`✓ ${user.name} liked ${targetName}`);
      return;
    }
    await p.click(sel("discover-pass-button"));
    await p.waitForTimeout(250);
  }
  throw new Error(`${user.name} never saw ${targetName} in discovery`);
}

async function main() {
  build();
  const server = await serve();
  const browser = await chromium.launch();
  const users = [];
  try {
    const marc = await newUser(browser, `Marc${RUN}`);
    const ana = await newUser(browser, `Ana${RUN}`);
    users.push(marc, ana);
    await onboard(marc, "man", "woman");
    await onboard(ana, "woman", "man");

    // One-sided like: no match yet.
    await findAndLike(ana, marc.name);
    await ana.page.waitForTimeout(500);
    if (await ana.page.$(sel("match-modal"))) throw new Error("a one-sided like must not match");

    // Mutual like → match celebration.
    await findAndLike(marc, ana.name);
    await marc.page.waitForSelector(sel("match-modal"), { timeout: 10_000 });
    console.log("✓ mutual like created a match");

    // Conversation in real time.
    await marc.page.click(sel("match-send-message-button"));
    await marc.page.fill(sel("conversation-input"), `Hey ${ana.name}, hiking this weekend?`);
    await marc.page.click(sel("conversation-send-button"));
    await marc.page.waitForSelector('[data-testid^="message-"]');

    await ana.page.click(sel("tab-matches"));
    await ana.page.waitForSelector('[data-testid^="match-row-"]', { timeout: 10_000 });
    await ana.page.click('[data-testid^="match-row-"]');
    await ana.page.waitForFunction((t) => document.body.innerText.includes(t), "hiking this weekend?", { timeout: 10_000 });
    // Ana opened the conversation: Marc's last message shows as read, live.
    await marc.page.waitForFunction(() => document.body.innerText.includes("Read"), null, { timeout: 10_000 });
    console.log("✓ read receipt shown");
    await ana.page.fill(sel("conversation-input"), "Gladly! Saturday?");
    await ana.page.click(sel("conversation-send-button"));
    await marc.page.waitForFunction(() => document.body.innerText.includes("Gladly! Saturday?"), null, { timeout: 10_000 });
    console.log("✓ messages delivered in real time both ways");

    // Notifications.
    await ana.page.getByRole("button", { name: /back/i }).first().click();
    await ana.page.click(sel("tab-activity"));
    await ana.page.waitForSelector('[data-testid^="notification-"]', { timeout: 10_000 });
    console.log("✓ notifications listed");

    // Account deletion.
    await ana.page.click(sel("tab-profile"));
    await ana.page.click(sel("profile-account-button"));
    await ana.page.click(sel("settings-delete-account-button"));
    await ana.page.fill(sel("delete-account-password-input"), PASSWORD);
    await ana.page.click(sel("delete-account-confirm-button"));
    await ana.page.waitForSelector(sel("welcome-register-button"), { timeout: 10_000 });
    const login = await fetch(`${API_URL}/auth/login`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ email: ana.email, password: PASSWORD })
    });
    if (login.status !== 401) throw new Error(`deleted account can still log in (${login.status})`);
    console.log("✓ account deleted");

    const errors = [...marc.errors, ...ana.errors];
    if (errors.length) throw new Error(`browser errors:\n${errors.join("\n")}`);
    console.log("\nCritical flow passed.");
  } catch (error) {
    for (const user of users) {
      await user.page.screenshot({ path: join(here, `failure-${user.name}.png`) }).catch(() => undefined);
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
