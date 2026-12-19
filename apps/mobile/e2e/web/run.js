/*
 * End-to-end test of the critical journey on the web build, with two real
 * browser sessions against a real API:
 *   sign up -> onboarding (profile + photo) -> discovery -> like -> match -> chat (realtime) -> notifications
 *
 * Usage:
 *   E2E_WEB_URL=http://localhost:8090 E2E_API_URL=http://localhost:18080 npm run e2e:web
 * The API must allow the web origin (ALLOWED_ORIGINS) and should run on a dedicated database.
 */
const fs = require("fs");
const os = require("os");
const path = require("path");
const zlib = require("zlib");

let chromium;
try {
  ({ chromium } = require("playwright"));
} catch {
  console.error("Playwright is required: npm i -D playwright (or use a global install).");
  process.exit(1);
}

const WEB_URL = process.env.E2E_WEB_URL || "http://localhost:8090";
const API_URL = process.env.E2E_API_URL || "http://localhost:18080";
const SHOTS = process.env.E2E_SCREENSHOTS || path.join(os.tmpdir(), "lueur-e2e");
const PASSWORD = "Password123";
const runId = Date.now().toString(36);
// First names only accept letters: derive a unique alphabetic suffix per run.
const suffix = Array.from(String(Date.now()).slice(-5), (d) => "abcdefghij"[Number(d)]).join("");
const ALICE = `Alice${suffix}`;
const BRUNO = `Bruno${suffix}`;

function crc32(buf) {
  let c;
  const table = [];
  for (let n = 0; n < 256; n++) {
    c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    table[n] = c >>> 0;
  }
  let crc = 0xffffffff;
  for (const b of buf) crc = table[(crc ^ b) & 0xff] ^ (crc >>> 8);
  return (crc ^ 0xffffffff) >>> 0;
}

/** Writes a solid-colour PNG so the test needs no image fixture. */
function makePng(file, w, h, [r, g, b]) {
  const chunk = (type, data) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const td = Buffer.concat([Buffer.from(type), data]);
    const crc = Buffer.alloc(4);
    crc.writeUInt32BE(crc32(td));
    return Buffer.concat([len, td, crc]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr[8] = 8;
  ihdr[9] = 2;
  const row = Buffer.alloc(1 + w * 3);
  for (let x = 0; x < w; x++) row.set([r, g, b], 1 + x * 3);
  const raw = Buffer.concat(Array.from({ length: h }, () => row));
  const png = Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", zlib.deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0))
  ]);
  fs.writeFileSync(file, png);
}

async function shot(page, name) {
  await page.waitForTimeout(700); // let images and animations settle
  await page.screenshot({ path: path.join(SHOTS, `${name}.png`) });
}

async function signUpAndOnboard(page, { email, firstName, gender, seeking, photo, prefix }) {
  await page.goto(WEB_URL);
  await page.getByTestId("welcome-signup").click();
  await page.getByTestId("signup-email").fill(email);
  await page.getByTestId("signup-password").fill(PASSWORD);
  await page.getByTestId("signup-confirm").fill(PASSWORD);
  await page.getByTestId("signup-adult").click();
  await shot(page, `${prefix}-01-signup`);
  await page.getByTestId("signup-submit").click();

  await page.getByTestId("onboarding-firstname").fill(firstName);
  await page.getByTestId("onboarding-day").fill("14");
  await page.getByTestId("onboarding-month").fill("02");
  await page.getByTestId("onboarding-year").fill("1994");
  await shot(page, `${prefix}-02-onboarding-identity`);
  await page.getByTestId("onboarding-next").click();

  await page.getByRole("radio", { name: gender }).click();
  // Default preferences include every gender: narrow them to the wanted one.
  for (const label of ["Des femmes", "Des hommes", "Des personnes non-binaires"]) {
    const box = page.getByRole("checkbox", { name: label });
    const checked = (await box.getAttribute("aria-checked")) === "true";
    if (checked !== (label === seeking)) await box.click();
  }
  await page.getByTestId("onboarding-next").click();

  const chooser = page.waitForEvent("filechooser");
  await page.getByTestId("photo-add-0").click();
  await (await chooser).setFiles(photo);
  await page.getByTestId("photo-slot-0").waitFor({ timeout: 20_000 });
  await shot(page, `${prefix}-03-onboarding-photos`);
  await page.getByTestId("onboarding-next").click();

  await page.getByRole("checkbox", { name: "Cuisine" }).click();
  await page.getByRole("checkbox", { name: "Voyages" }).click();
  await page.getByTestId("onboarding-next").click();
  await page.getByTestId("onboarding-next").click(); // skip location
  await page.getByTestId("discover-screen").waitFor();
}

/** Passes on other profiles (left over from earlier runs) until `name` is on top, then likes it. */
async function likeWhenOnTop(page, name) {
  const like = page.getByRole("button", { name: `Aimer ${name}` });
  for (let i = 0; i < 30; i++) {
    if (await like.isVisible().catch(() => false)) {
      await like.click();
      return;
    }
    if (
      await page
        .getByTestId("swipe-pass")
        .isVisible()
        .catch(() => false)
    ) {
      await page.getByTestId("swipe-pass").click();
    }
    await page.waitForTimeout(600);
  }
  throw new Error(`${name} never reached the top of the deck`);
}

async function main() {
  fs.mkdirSync(SHOTS, { recursive: true });
  const health = await fetch(`${API_URL}/health`)
    .then((r) => r.status)
    .catch(() => 0);
  if (health !== 200) throw new Error(`API not healthy at ${API_URL}`);

  const photoA = path.join(SHOTS, "photo-a.png");
  const photoB = path.join(SHOTS, "photo-b.png");
  makePng(photoA, 480, 600, [142, 59, 101]);
  makePng(photoB, 480, 600, [46, 64, 87]);

  const browser = await chromium.launch();
  const viewport = { width: 420, height: 860 };
  const a = await (await browser.newContext({ viewport })).newPage();
  const b = await (await browser.newContext({ viewport, colorScheme: "dark" })).newPage();
  for (const [name, p] of [
    ["A", a],
    ["B", b]
  ]) {
    p.on("pageerror", (e) => console.error(`[${name}] page error:`, e.message));
  }

  try {
    console.log("1. Alice signs up and completes onboarding");
    await signUpAndOnboard(a, {
      email: `alice.${runId}@e2e.test`,
      firstName: ALICE,
      gender: "Femme",
      seeking: "Des hommes",
      photo: photoA,
      prefix: "a"
    });
    await shot(a, "a-04-discover-empty");

    console.log("2. Bruno signs up and completes onboarding");
    await signUpAndOnboard(b, {
      email: `bruno.${runId}@e2e.test`,
      firstName: BRUNO,
      gender: "Homme",
      seeking: "Des femmes",
      photo: photoB,
      prefix: "b"
    });

    console.log("3. Bruno sees Alice and likes her");
    await b.getByTestId("swipe-like").waitFor({ timeout: 15_000 });
    await shot(b, "b-04-discover-card");
    await likeWhenOnTop(b, ALICE);

    console.log("4. Alice comes back to discovery, sees Bruno and likes him back -> match");
    await a.getByTestId("tab-matches").click();
    await a.getByTestId("tab-discover").click();
    await likeWhenOnTop(a, BRUNO);
    await a.getByTestId("match-modal").waitFor({ timeout: 10_000 });
    await shot(a, "a-05-match");
    await a.getByTestId("match-send-message").click();

    console.log("5. Alice sends the first message");
    await a.getByTestId("chat-screen").waitFor();
    await a.getByTestId("chat-input").fill("Salut Bruno ! Toi aussi tu aimes cuisiner ?");
    await a.getByTestId("chat-send").click();
    await a.getByTestId("chat-screen").getByText("Salut Bruno ! Toi aussi tu aimes cuisiner ?").waitFor();

    console.log("6. Bruno receives it in his conversation list and replies");
    await b.getByTestId("tab-matches").click();
    await b.getByTestId(`conversation-${ALICE}`).waitFor({ timeout: 20_000 });
    await shot(b, "b-05-conversations");
    await b.getByTestId(`conversation-${ALICE}`).click();
    await b.getByTestId("chat-screen").getByText("Salut Bruno ! Toi aussi tu aimes cuisiner ?").waitFor();
    await b.getByTestId("chat-input").fill("Oui, surtout les pâtes fraîches !");
    await b.getByTestId("chat-send").click();

    console.log("7. Alice gets the reply in real time and a read receipt");
    await a.getByTestId("chat-screen").getByText("Oui, surtout les pâtes fraîches !").waitFor({ timeout: 15_000 });
    await a.getByTestId("chat-screen").getByText(/· Lu/).waitFor({ timeout: 15_000 });
    await shot(a, "a-06-chat");
    await shot(b, "b-06-chat");

    console.log("8. Bruno's activity feed lists the match");
    await b.getByRole("button", { name: "Retour" }).first().click();
    await b.getByTestId("tab-activity").click();
    await b.getByText("Nouveau match").first().waitFor({ timeout: 10_000 });
    await shot(b, "b-07-activity");

    await a.getByRole("button", { name: "Retour" }).first().click();
    await a.getByTestId("tab-me").click();
    await a.getByTestId("my-profile-screen").waitFor();
    await shot(a, "a-07-profile");

    console.log(`\nE2E OK — screenshots in ${SHOTS}`);
  } catch (error) {
    await shot(a, "failure-a").catch(() => undefined);
    await shot(b, "failure-b").catch(() => undefined);
    console.error(`\nE2E FAILED: ${error.message}\nScreenshots in ${SHOTS}`);
    process.exitCode = 1;
  } finally {
    await browser.close();
  }
}

main();
