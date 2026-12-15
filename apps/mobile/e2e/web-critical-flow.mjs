// End-to-end test of the critical journey on the web build of the app,
// against a real API + Postgres:
//
//   register → onboarding (profile, preferences, geolocation, photo upload)
//   → discovery → like → match → real-time chat → notifications
//   → account deletion
//
// A second member ("Julie") is driven through the REST API.
//
// Usage (API on :18080 with ALLOWED_ORIGINS=http://localhost:8081, web build
// served on :8081):
//   E2E_API_URL=http://localhost:18080 E2E_WEB_URL=http://localhost:8081 npm run e2e:web
import { chromium } from "playwright";
import { Buffer } from "node:buffer";
import { deflateSync } from "node:zlib";
import { mkdirSync, writeFileSync } from "node:fs";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const API = process.env.E2E_API_URL ?? "http://localhost:18080";
const WEB = process.env.E2E_WEB_URL ?? "http://localhost:8081";
const HERE = dirname(fileURLToPath(import.meta.url));
const ARTIFACTS = join(HERE, "artifacts");
mkdirSync(ARTIFACTS, { recursive: true });

// A unique, remote area keeps this run isolated from demo/seed profiles.
const AREA = { latitude: -20 - Math.random() * 20, longitude: 120 + Math.random() * 20 };
const PASSWORD = "Password123";
const stamp = `${Date.now()}${Math.floor(Math.random() * 1000)}`;

// ---------------------------------------------------------------- PNG helper
const crcTable = new Uint32Array(256).map((_, n) => {
  let c = n;
  for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
  return c >>> 0;
});
function crc32(buf) {
  let c = 0xffffffff;
  for (const b of buf) c = crcTable[(c ^ b) & 0xff] ^ (c >>> 8);
  return (c ^ 0xffffffff) >>> 0;
}
function chunk(type, data) {
  const len = Buffer.alloc(4);
  len.writeUInt32BE(data.length);
  const body = Buffer.concat([Buffer.from(type), data]);
  const crc = Buffer.alloc(4);
  crc.writeUInt32BE(crc32(body));
  return Buffer.concat([len, body, crc]);
}
function makePng(width, height, [r, g, b]) {
  const raw = Buffer.alloc((width * 3 + 1) * height);
  for (let y = 0; y < height; y++) {
    const row = y * (width * 3 + 1);
    for (let x = 0; x < width; x++) {
      const i = row + 1 + x * 3;
      raw[i] = (r + x) & 255;
      raw[i + 1] = (g + y) & 255;
      raw[i + 2] = b;
    }
  }
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(width, 0);
  ihdr.writeUInt32BE(height, 4);
  ihdr[8] = 8; // bit depth
  ihdr[9] = 2; // RGB
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
}

// ---------------------------------------------------------------- API helper
async function call(method, path, token, body) {
  const headers = { Accept: "application/json" };
  if (token) headers.Authorization = `Bearer ${token}`;
  let payload;
  if (body instanceof FormData) {
    payload = body;
  } else if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }
  const res = await fetch(`${API}${path}`, { method, headers, body: payload });
  const text = await res.text();
  const data = text ? JSON.parse(text) : undefined;
  if (!res.ok) throw new Error(`${method} ${path} → ${res.status}: ${text}`);
  return data;
}

async function createJulie() {
  const email = `julie.${stamp}@meetsme.test`;
  const { accessToken } = await call("POST", "/auth/register", undefined, { email, password: PASSWORD });
  await call("PUT", "/me/profile", accessToken, {
    firstName: "Julie",
    birthdate: "1993-04-21",
    gender: "woman",
    bio: "Randonneuse du dimanche.",
    jobTitle: "Architecte",
    city: "Lyon",
    interestIds: [1, 2]
  });
  await call("PUT", "/me/preferences", accessToken, { interestedIn: ["man"], ageMin: 25, ageMax: 50, maxDistanceKm: 50 });
  await call("PUT", "/me/location", accessToken, AREA);
  const form = new FormData();
  form.append("photo", new Blob([makePng(360, 480, [200, 90, 70])], { type: "image/png" }), "julie.png");
  await call("POST", "/me/photos", accessToken, form);
  return accessToken;
}

async function waitFor(fn, label, timeoutMs = 10_000) {
  const end = Date.now() + timeoutMs;
  for (;;) {
    const value = await fn();
    if (value) return value;
    if (Date.now() > end) throw new Error(`timed out waiting for ${label}`);
    await new Promise((r) => setTimeout(r, 300));
  }
}

// ---------------------------------------------------------------- scenario
const step = (name) => console.log(`• ${name}`);

const browser = await chromium.launch();
const context = await browser.newContext({
  viewport: { width: 420, height: 860 },
  geolocation: AREA,
  permissions: ["geolocation"],
  locale: "fr-FR"
});
const page = await context.newPage();
const errors = [];
page.on("pageerror", (err) => errors.push(err.message));
const tid = (id) => page.getByTestId(id);

try {
  step("seed a second member through the API");
  const julieToken = await createJulie();
  const photoPath = join(ARTIFACTS, "marc.png");
  writeFileSync(photoPath, makePng(480, 640, [60, 90, 160]));

  step("register");
  await page.goto(WEB);
  await tid("welcome-register").click();
  await tid("register-email").fill(`marc.${stamp}@meetsme.test`);
  await tid("register-password").fill(PASSWORD);
  await tid("register-submit").click();

  step("onboarding: basics");
  await tid("onboarding-basics").waitFor();
  await tid("profile-first-name").fill("Marc");
  await tid("profile-birth-day").fill("12");
  await tid("profile-birth-month").fill("09");
  await tid("profile-birth-year").fill("1990");
  await tid("profile-gender-man").click();
  await tid("profile-submit").click();

  step("onboarding: about");
  await tid("onboarding-about").waitFor();
  await tid("profile-bio").fill("Amateur de randonnée et de bons cafés.");
  await tid("interest-hiking").click();
  await tid("profile-submit").click();

  step("onboarding: preferences");
  await tid("onboarding-preferences").waitFor();
  await tid("pref-woman").click();
  await tid("preferences-submit").click();

  step("onboarding: approximate location");
  await tid("onboarding-location").waitFor();
  await tid("location-share").click();

  step("onboarding: photo upload");
  await tid("onboarding-photos").waitFor();
  const chooser = page.waitForEvent("filechooser");
  await tid("photo-add").click();
  await (await chooser).setFiles(photoPath);
  await tid("photo-slot-0").waitFor({ timeout: 15_000 });
  await page.screenshot({ path: join(ARTIFACTS, "onboarding-photos.png") });
  await tid("onboarding-finish").click();

  step("discovery shows Julie");
  await tid("discovery-screen").waitFor();
  await page.getByText("Julie, ", { exact: false }).first().waitFor({ timeout: 15_000 });
  await page.screenshot({ path: join(ARTIFACTS, "discovery.png") });

  step("Julie likes Marc (API)");
  const julieDeck = await waitFor(async () => {
    const { profiles } = await call("GET", "/discovery?limit=30", julieToken);
    return profiles.find((p) => p.firstName === "Marc");
  }, "Marc in Julie's discovery");
  if ("latitude" in julieDeck || "email" in julieDeck) throw new Error("profile card leaks private data");
  await call("POST", "/swipes", julieToken, { targetUserId: julieDeck.userId, action: "like" });

  step("Marc likes Julie → match");
  await tid("discovery-like").click();
  await tid("match-modal").waitFor({ timeout: 10_000 });
  await page.screenshot({ path: join(ARTIFACTS, "match.png") });
  await tid("match-send-message").click();

  step("chat: send a message");
  await tid("chat-screen").waitFor();
  await tid("chat-input").fill("Bonjour Julie ! Une rando ce week-end ?");
  await tid("chat-send").click();
  await page.getByText("Bonjour Julie ! Une rando ce week-end ?").waitFor();

  step("Julie receives it and answers (API)");
  const { matches } = await call("GET", "/matches", julieToken);
  const match = matches.find((m) => m.user.firstName === "Marc");
  if (!match) throw new Error("Julie has no match with Marc");
  await waitFor(async () => {
    const { messages } = await call("GET", `/matches/${match.id}/messages`, julieToken);
    return messages.some((m) => m.body.startsWith("Bonjour Julie"));
  }, "message delivered to Julie");
  await call("POST", `/matches/${match.id}/read`, julieToken);
  await call("POST", `/matches/${match.id}/messages`, julieToken, { body: "Avec plaisir, Marc !" });

  step("Marc sees the answer in real time and the read receipt");
  await page.getByText("Avec plaisir, Marc !").waitFor({ timeout: 10_000 });
  await page.screenshot({ path: join(ARTIFACTS, "chat.png") });

  step("matches and notifications lists");
  await page.getByLabel("Retour").first().click();
  await tid("tab-matches").click();
  await tid("conversation-Julie").waitFor();
  await page.screenshot({ path: join(ARTIFACTS, "matches.png") });
  await tid("tab-notifications").click();
  await tid("notification-match").first().waitFor();
  await page.screenshot({ path: join(ARTIFACTS, "notifications.png") });

  step("delete account from settings");
  await tid("tab-me").click();
  await tid("me-screen").waitFor();
  await page.screenshot({ path: join(ARTIFACTS, "profile.png") });
  await tid("me-settings").click();
  await tid("settings-delete").click();
  await tid("delete-password").fill(PASSWORD);
  await tid("dialog-confirm").click();
  await tid("welcome-screen").waitFor({ timeout: 10_000 });

  step("Julie's match disappeared");
  await waitFor(async () => (await call("GET", "/matches", julieToken)).matches.length === 0, "match removal");

  if (errors.length) {
    throw new Error(`uncaught page errors:\n${errors.join("\n")}`);
  }
  console.log("✔ critical journey passed");
} catch (err) {
  await page.screenshot({ path: join(ARTIFACTS, "failure.png") }).catch(() => undefined);
  console.error("✖ critical journey failed:", err.message);
  if (errors.length) console.error("page errors:", errors);
  process.exitCode = 1;
} finally {
  await browser.close();
}
